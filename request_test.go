package gintest

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func Test_buildHTTPRequest(t *testing.T) {
	req := buildHTTPRequest(http.MethodGet, nil, gin.Params{
		gin.Param{
			Key:   "id",
			Value: "1",
		},
	}, url.Values{
		"key": []string{"value"},
	})
	assert.Equal(t, http.MethodGet, req.Method)
	assert.Equal(t, "http://localhost/1?key=value", req.URL.String())
}

func Test_buildRouterPath(t *testing.T) {
	path := buildRouterPath(gin.Params{
		gin.Param{
			Key:   "id",
			Value: "1",
		},
	})
	assert.Equal(t, "/:id", path)
}

func TestDoRequest(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		type Data struct {
			A string `uri:"a"`
			B string `form:"b"`
			C string `json:"c"`
		}
		req := Data{
			A: "a",
			B: "b",
			C: "c",
		}
		handleFunc := func(c *gin.Context) {
			var req Data
			assert.NoError(t, c.ShouldBindUri(&req))
			assert.Equal(t, req.A, "a")
			assert.NoError(t, c.ShouldBindQuery(&req))
			assert.Equal(t, req.B, "b")
			assert.NoError(t, c.ShouldBindJSON(&req))
			assert.Equal(t, req.C, "c")

			c.JSON(http.StatusOK, ResponseBody{Data: lo.Must(json.Marshal(req))})
		}

		var resp Data
		assert.NoError(t, json.Unmarshal(DoRequest(t, handleFunc, req).Data, &resp))
		assert.Equal(t, req, resp)
	})
	t.Run("With Gin Ctx Value", func(t *testing.T) {
		type ContextData struct {
			UserID   int    `json:"userId"`
			Username string `json:"username"`
		}

		contextData := ContextData{
			UserID:   123,
			Username: "testuser",
		}

		handleFunc := func(c *gin.Context) {
			// 从上下文中获取值
			value, exists := c.Get("contextData")
			assert.True(t, exists)
			data, ok := value.(ContextData)
			assert.True(t, ok)
			assert.Equal(t, contextData, data)

			c.JSON(http.StatusOK, ResponseBody{Data: lo.Must(json.Marshal(data))})

		}

		var resp ContextData
		result := DoRequest(t, handleFunc, nil, SetCtx("contextData", contextData))
		assert.NoError(t, json.Unmarshal(result.Data, &resp))
		assert.Equal(t, contextData, resp)
	})
	t.Run("JSON body string", func(t *testing.T) {
		type Data struct {
			A string `json:"a"`
			B string `json:"b"`
			C string `json:"c"`
		}
		req := Data{
			A: "a",
			B: "b",
			C: "c",
		}
		handleFunc := func(c *gin.Context) {
			var req Data
			assert.NoError(t, c.ShouldBindJSON(&req))
			assert.Equal(t, req.A, "a")
			assert.Equal(t, req.B, "b")
			assert.Equal(t, req.C, "c")

			c.JSON(http.StatusOK, ResponseBody{Data: lo.Must(json.Marshal(req))})
		}

		var resp Data
		assert.NoError(t, json.Unmarshal(DoRequest(t, handleFunc, `
				{
					"a": "a",
					"b": "b",
					"c": "c"
				}
		`).Data, &resp))
		assert.Equal(t, req, resp)
	})
}
