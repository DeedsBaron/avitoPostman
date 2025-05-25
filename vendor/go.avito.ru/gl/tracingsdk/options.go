/* // options example

// func With{SomeOption}(...) Option
// func WithMW(mw ...func(T)T)

type options struct {
    someOption string
}

type Option func(*options)

type T struct {
    options // embeding to be able to use T.someOption
}

func New(opts ...Option) *T {
    o := options{
        someOption: "default values here"
    }
    for _, opt := range opts {
        opt(&o)
    }
    return &T{options: o}
}

// WithSomeOption sets some option
func WithSomeOption(some string) Option {
    return func(o *options) { o.someOption = some }
}

*/

package tracingsdk
