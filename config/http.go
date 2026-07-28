package config

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"path"
	"runtime/debug"
	"strings"
	"time"

	"github.com/fighterlyt/log"
	"github.com/fighterlyt/tools/helpers"
	"github.com/fighterlyt/tools/tracing"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/buffer"
)

func wrapTracing(c *gin.Context) {
	var (
		ctx  = c.Request.Context()
		span tracing.Span
	)

	ctx, span = tracing.Start(ctx, c.Request.URL.String())
	c.Request = c.Request.WithContext(ctx)

	c.Next()

	span.End(nil, nil)
}
func (c *HTTPConfig) build(logger log.Logger, panicNotify func(string)) (engine *gin.Engine, router, godRouter gin.IRouter, err error) { //nolint:lll,unparam //error是预留的
	var (
		prefix       = c.Prefix
		gzipExcludes = make([]string, 0, len(httpDefaultNonGzip)+len(c.GzipExclude))
	)

	if c.Port <= 0 {
		return nil, nil, nil, nil
	}

	for _, item := range httpDefaultNonGzip {
		gzipExcludes = append(gzipExcludes, path.Join(prefix, item))
	}

	for _, item := range c.GzipExclude {
		gzipExcludes = append(gzipExcludes, path.Join(prefix, item))
	}

	pprofPrefix := path.Join(c.Prefix, pprof.DefaultPrefix)

	gin.SetMode(gin.ReleaseMode)

	engine = gin.New()

	engine.Use(wrapTracing)

	engine.Use(gzip.Gzip(gzip.DefaultCompression, gzip.WithExcludedPaths(gzipExcludes), gzip.WithExcludedPathsRegexs([]string{`/debug/`}))) //nolint:lll

	engine.Use(Ginzap(logger, `2006-01-02 15:04:05.000`, false))

	engine.Use(gin.CustomRecovery(func(c *gin.Context, err interface{}) {
		if panicNotify != nil {
			panicNotify(fmt.Sprintf(`发生panic[%v][%s]`, err, string(debug.Stack())))
		}

		_ = c.AbortWithError(http.StatusInternalServerError, fmt.Errorf(`%v[%s]`, err, string(debug.Stack())))
	}))

	router = engine.Group(c.Prefix)

	if c.GodKey != `` {
		godRouter = engine.Group(`god`)
	}

	pprof.Register(engine, `/`+pprofPrefix)

	engine.GET(path.Join(prefix, `metrics`), func(c *gin.Context) {
		promhttp.Handler().ServeHTTP(c.Writer, c.Request)
	})

	return engine, router, godRouter, nil
}

type HTTPConfig struct {
	GodKey      string   `toml:"godKey"`
	Prefix      string   `toml:"prefix"`
	GzipExclude []string `toml:"gzipExclude"`
	Port        int      `toml:"port"`
}

func Ginzap(logger log.Logger, timeFormat string, utc bool) gin.HandlerFunc {
	ignoresDict := sliceStringToDict(ginLogIgnore)

	// ignorePrefixDict :=sliceStringToDict(ginLogIgnorePrefix)

	return func(c *gin.Context) {
		path := c.Request.URL.Path

		if _, ok := ignoresDict[path]; ok {
			c.Next()
			return
		}

		var (
			ctx = c.Request.Context()
			blw = &bodyLogWriter{
				body:           bytes.NewBufferString(""),
				ResponseWriter: c.Writer,
			}
			start = time.Now()
			query = c.Request.URL.RawQuery
			data  = &buffer.Buffer{}
		)

		c.Writer = blw

		if c.Request.Body != nil {
			_, _ = io.Copy(data, c.Request.Body)
		}

		body := data.String()
		displayBody := ginZapGetDisplayBody(body)

		c.Request.Body = io.NopCloser(strings.NewReader(body))

		c.Next()

		end := ginZapGetEnd(utc)
		latency := end.Sub(start)

		headerData := &buffer.Buffer{}
		_ = c.Request.Header.Write(headerData)
		fields := []zap.Field{
			zap.Int("status", c.Writer.Status()),
			zap.String("method", c.Request.Method),
			zap.String(`body`, displayBody),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("user-agent", c.Request.UserAgent()),
			zap.String("time", end.Format(timeFormat)),
			zap.Duration("latency", latency),
			zap.Int(`size`, c.Writer.Size()),
			zap.Int64(`req-size`, c.Request.ContentLength),
			zap.String(`response`, blw.body.String()),
			zap.String(`headers`, headerData.String()),
			zap.String(`traceID`, tracing.GetTxIDFromContext(ctx)),
		}

		for _, key := range c.GetStringSlice(GinzapExtra) {
			fields = append(fields, zap.Any(key, c.GetString(key)))
		}

		ginZapLog(c, logger, fields...)
	}
}

func ginZapGetEnd(utc bool) time.Time {
	end := time.Now()

	if utc {
		return end.UTC()
	}

	return end
}

func ginZapLog(c *gin.Context, logger log.Logger, fields ...zap.Field) {
	if len(c.Errors) > 0 {
		// Append error field if this is an erroneous request.
		for _, e := range c.Errors.Errors() {
			logger.Error(e, fields...)
		}
	} else {
		logger.Info(``, fields...)
	}
}

func ginZapGetDisplayBody(body string) string {
	displayBody := body

	if len(body) > logMaxSize {
		return `大于4K,请查看日志`
	}

	return displayBody
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w bodyLogWriter) WriteString(s string) (n int, err error) {
	w.body.WriteString(s)

	return w.ResponseWriter.WriteString(s)
}
func recoveryWithZap(logger log.Logger, stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				httpRequest, _ := httputil.DumpRequest(c.Request, false)

				if recoveryWithBrokenPipe(err, logger, c, httpRequest) {
					return
				}

				recoveryWithoutBrokenPipe(err, logger, httpRequest, c, stack)
			}
		}()
		c.Next()
	}
}

func recoveryWithoutBrokenPipe(err interface{}, logger log.Logger, request []byte, ctx *gin.Context, stack bool) {
	if stack {
		logger.Error("[Recovery from panic]",
			zap.Time("time", time.Now()),
			zap.Any("error", err),
			zap.String("request", string(request)),
			zap.String("stack", string(debug.Stack())),
		)
	} else {
		logger.Error("[Recovery from panic]",
			zap.Time("time", time.Now()),
			zap.Any("error", err),
			zap.String("request", string(request)),
		)
	}

	ctx.AbortWithStatus(http.StatusInternalServerError)
}

func recoveryWithBrokenPipe(err interface{}, logger log.Logger, ctx *gin.Context, request []byte) bool {
	var (
		brokenPipe bool
		ok         bool
		ne         *net.OpError
		se         *os.SyscallError
	)
	// Check for a broken connection, as it is not really a
	// condition that warrants a panic stack trace.

	if ne, ok = err.(*net.OpError); ok {
		if se, ok = ne.Err.(*os.SyscallError); ok { //nolint:errorlint //需要获取真实实现
			if helpers.ContainsSub(strings.ToLower(se.Error()), "broken pipe", "connection reset by peer") {
				brokenPipe = true
			}
		}
	}

	if !brokenPipe {
		return false
	}

	logger.Error(ctx.Request.URL.Path,
		zap.Any("error", err),
		zap.String("request", string(request)),
	)
	// If the connection is dead, we can't write a status to it.
	helpers.CtxError(ctx, err.(error))
	ctx.Abort()

	return true
}

var (
	dynamicURL []string
)

func AddDynamicURL(urls ...string) {
	dynamicURL = append(dynamicURL, urls...)
}

const (
	logMaxSize = 4 * 1024
)

func sliceStringToDict(slice []string) map[string]struct{} {
	dict := make(map[string]struct{}, len(slice))

	for _, elem := range slice {
		dict[elem] = struct{}{}
	}

	return dict
}

const (
	GinzapExtra = `ginzapExtra`
)

var (
	ginLogIgnore       []string
	ginLogIgnorePrefix []string
)

func AddGinLogIgnore(ignores ...string) {
	ginLogIgnore = append(ginLogIgnore, ignores...)
}

func AddGinLogIgnorePrefix(ignores ...string) {
	ginLogIgnorePrefix = append(ginLogIgnorePrefix, ignores...)
}
