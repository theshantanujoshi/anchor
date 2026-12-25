package regex

import "github.com/theshantanujoshi/anchor/internal/native"

type JavaScriptRuntimeOptions = native.PoolOptions
type JavaScriptRuntime struct{ pool *native.Pool }

func NewJavaScriptRuntime(options JavaScriptRuntimeOptions) (*JavaScriptRuntime, error) {
	p, e := native.NewPool(options)
	if e != nil {
		return nil, e
	}
	return &JavaScriptRuntime{pool: p}, nil
}
func (r *JavaScriptRuntime) Close() error { return r.pool.Close() }
