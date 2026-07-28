package gin

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestParam(t *testing.T) {
	var (
		engine = gin.Default()
		err    error
		value  int64
	)
	engine.Handle(http.MethodPost, "/test/:id", func(c *gin.Context) {
		value, err = Param(c, `id`, func(data string) (int64, error) {
			return strconv.ParseInt(data, 10, 64)
		})
	})

	type args[T any] struct {
		convert func(data string) (T, error)
	}

	type testCase[T any] struct {
		name    string
		want    T
		wantErr bool
		callURL string
	}

	tests := []testCase[int64]{
		{
			name:    `整数转换1`,
			want:    int64(1),
			callURL: "/test/1",
			wantErr: false,
		},
		{
			name:    `整数转换`,
			want:    int64(2),
			callURL: "/test/2",
			wantErr: false,
		},
		{
			name:    `整数转换错误`,
			want:    int64(1),
			callURL: "/test/a",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, tt.callURL, nil)
			engine.ServeHTTP(w, req)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, value)
			t.Log(tt.name, value)
		})
	}
}
