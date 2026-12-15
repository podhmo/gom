package goiface

// Client is a small stand-in for APIs with variadic construction
// options (the gom#668 shape).
type Client struct {
	HTTPClient int64
}

// ClientOptionsFunc is the defined function type accepted by
// NewClient's variadic parameter.
type ClientOptionsFunc func(*Client)

// WithHTTPClient deliberately returns the raw func type rather than
// ClientOptionsFunc. Go can assign it at a call site, but Gom does not
// yet insert that implicit conversion.
func WithHTTPClient(v int64) func(*Client) {
	return func(c *Client) { c.HTTPClient = v }
}

// NewClient applies variadic construction options.
func NewClient(opts ...ClientOptionsFunc) (*Client, error) {
	c := &Client{}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}
