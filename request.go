package gintest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"reflect"
	"runtime"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type Response interface {
}

type ResponseBody struct {
	Code int32           `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data,omitempty"`
}

// RequestOption 定义请求选项的函数类型
type RequestOption func(*gin.Context)

// SetCtx 设置gin上下文的键值对
func SetCtx(key string, val any) RequestOption {
	return func(c *gin.Context) {
		c.Set(key, val)
	}
}

func DoRequest(t *testing.T, handlerFunc gin.HandlerFunc, request any, opts ...RequestOption) (response ResponseBody) {
	handlerFuncName := runtime.FuncForPC(reflect.ValueOf(handlerFunc).Pointer()).Name()
	fmt.Println("\n\n======正在执行", handlerFuncName, "======")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	// 应用所有请求选项
	for _, opt := range opts {
		opt(c)
	}
	r.Use(func(c *gin.Context) {
		for _, opt := range opts {
			opt(c)
		}
		c.Next()
	})

	switch request := request.(type) {
	case *http.Request:
		c.Request = request
		handlerFunc(c)

	case string: // JSON body
		req := buildHTTPRequest(http.MethodGet, bytes.NewReader([]byte(request)), nil, nil)
		r.Any("/", handlerFunc)
		r.ServeHTTP(w, req)

	default:
		param, query := parseRequestStruct(request)
		routePath := buildRouterPath(param)
		r.Any(routePath, handlerFunc)

		requestBytes, err := json.Marshal(request)
		require.NoError(t, err)
		req := buildHTTPRequest(http.MethodGet, bytes.NewReader(requestBytes), param, query)
		r.ServeHTTP(w, req)
	}
	body := w.Body.Bytes()
	require.NoError(t, json.Unmarshal(body, &response), string(body))
	return
}

func parseRequestStruct(s any) (param gin.Params, query url.Values) {
	if s == nil {
		return nil, nil
	}
	if reflect.TypeOf(s).Kind() == reflect.Ptr {
		s = reflect.ValueOf(s).Elem().Interface()
	}

	query = make(url.Values)
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		switch {
		case field.Type.Kind() == reflect.Struct:
			return parseRequestStruct(v.Field(i).Interface())
		case field.Tag.Get("uri") != "":
			param = append(param, gin.Param{
				Key:   field.Tag.Get("uri"),
				Value: fmt.Sprintf("%v", v.Field(i).Interface()),
			})
		case field.Tag.Get("form") != "":
			query.Add(field.Tag.Get("form"), fmt.Sprintf("%v", v.Field(i).Interface()))
		}
	}
	return
}

func buildRouterPath(params gin.Params) string {
	var routerPath = "/"
	for _, p := range params {
		routerPath = path.Join(routerPath, fmt.Sprintf(":%s", p.Key))
	}
	return routerPath
}

func buildHTTPRequest(method string, body io.Reader, params gin.Params, query url.Values) (req *http.Request) {
	URL := url.URL{
		Scheme: "http",
		Path:   "localhost",
	}
	for _, p := range params {
		URL.Path = path.Join(URL.Path, p.Value)
	}
	URL.RawQuery = query.Encode()

	req = httptest.NewRequest(method, URL.String(), body)

	return req
}
