package gin

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type testInt64 int64

func TestSingleArgument_Validate(t *testing.T) {
	argument := SingleArgument[testInt64]{}

	require.Error(t, argument.Validate())
}

func TestGetDomain(t *testing.T) {
	engine := gin.Default()

	var (
		domain = `test.abc.com:1971`
		wg     = &sync.WaitGroup{}
	)

	wg.Add(1)

	engine.GET("/", func(c *gin.Context) {
		require.EqualValues(t, GetDomain(c.Request), domain)

		t.Log(GetDomain(c.Request))
		wg.Done()
	})

	go func() {
		engine.Run(":8080")
	}()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, `http://localhost:8080`, nil)
	require.NoError(t, err)

	req.Header.Set(`Referer`, `https://`+domain)

	_, err = http.DefaultClient.Do(req)

	require.NoError(t, err)

	wg.Wait()
}
