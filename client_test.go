// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/internal"
	"github.com/dodopayments/dodopayments-go/option"
)

type closureTransport struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (t *closureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.fn(req)
}

func TestUserAgentHeader(t *testing.T) {
	var userAgent string
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					userAgent = req.Header.Get("User-Agent")
					return &http.Response{
						StatusCode: http.StatusOK,
					}, nil
				},
			},
		}),
	)
	_, _ = client.CheckoutSessions.New(context.Background(), dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if userAgent != fmt.Sprintf("DodoPayments/Go %s", internal.PackageVersion) {
		t.Errorf("Expected User-Agent to be correct, but got: %#v", userAgent)
	}
}

func TestRetryAfter(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
	)
	_, err := client.CheckoutSessions.New(context.Background(), dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	attempts := len(retryCountHeaders)
	if attempts != 3 {
		t.Errorf("Expected %d attempts, got %d", 3, attempts)
	}

	expectedRetryCountHeaders := []string{"0", "1", "2"}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestDeleteRetryCountHeader(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
		option.WithHeaderDel("X-Stainless-Retry-Count"),
	)
	_, err := client.CheckoutSessions.New(context.Background(), dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	expectedRetryCountHeaders := []string{"", "", ""}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestOverwriteRetryCountHeader(t *testing.T) {
	retryCountHeaders := make([]string, 0)
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					retryCountHeaders = append(retryCountHeaders, req.Header.Get("X-Stainless-Retry-Count"))
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After"): []string{"0.1"},
						},
					}, nil
				},
			},
		}),
		option.WithHeader("X-Stainless-Retry-Count", "42"),
	)
	_, err := client.CheckoutSessions.New(context.Background(), dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}

	expectedRetryCountHeaders := []string{"42", "42", "42"}
	if !reflect.DeepEqual(retryCountHeaders, expectedRetryCountHeaders) {
		t.Errorf("Expected %v retry count headers, got %v", expectedRetryCountHeaders, retryCountHeaders)
	}
}

func TestRetryAfterMs(t *testing.T) {
	attempts := 0
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					return &http.Response{
						StatusCode: http.StatusTooManyRequests,
						Header: http.Header{
							http.CanonicalHeaderKey("Retry-After-Ms"): []string{"100"},
						},
					}, nil
				},
			},
		}),
	)
	_, err := client.CheckoutSessions.New(context.Background(), dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}
	if want := 3; attempts != want {
		t.Errorf("Expected %d attempts, got %d", want, attempts)
	}
}

func TestContextCancel(t *testing.T) {
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.CheckoutSessions.New(cancelCtx, dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if err == nil {
		t.Error("Expected there to be a cancel error")
	}
}

func TestContextCancelDelay(t *testing.T) {
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	cancelCtx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
	defer cancel()
	_, err := client.CheckoutSessions.New(cancelCtx, dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
				ProductID: dodopayments.F("product_id"),
				Quantity:  dodopayments.F(int64(0)),
			}}),
		},
	})
	if err == nil {
		t.Error("expected there to be a cancel error")
	}
}

func TestContextDeadline(t *testing.T) {
	testTimeout := time.After(3 * time.Second)
	testDone := make(chan struct{})

	deadline := time.Now().Add(100 * time.Millisecond)
	deadlineCtx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	go func() {
		client := dodopayments.NewClient(
			option.WithBearerToken("My Bearer Token"),
			option.WithHTTPClient(&http.Client{
				Transport: &closureTransport{
					fn: func(req *http.Request) (*http.Response, error) {
						<-req.Context().Done()
						return nil, req.Context().Err()
					},
				},
			}),
		)
		_, err := client.CheckoutSessions.New(deadlineCtx, dodopayments.CheckoutSessionNewParams{
			CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
				ProductCart: dodopayments.F([]dodopayments.ProductItemReqParam{{
					ProductID: dodopayments.F("product_id"),
					Quantity:  dodopayments.F(int64(0)),
				}}),
			},
		})
		if err == nil {
			t.Error("expected there to be a deadline error")
		}
		close(testDone)
	}()

	select {
	case <-testTimeout:
		t.Fatal("client didn't finish in time")
	case <-testDone:
		if diff := time.Since(deadline); diff < -30*time.Millisecond || 30*time.Millisecond < diff {
			t.Fatalf("client did not return within 30ms of context deadline, got %s", diff)
		}
	}
}

func TestPathParametersStayInOneSegment(t *testing.T) {
	var path string
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithMaxRetries(0),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					path = req.URL.EscapedPath()
					return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
				},
			},
		}),
	)
	for name, call := range map[string]func(value string) error{
		"id of client.CheckoutSessions.Get": func(value string) error {
			_, err := client.CheckoutSessions.Get(context.Background(), value)
			return err
		},
		"evidence_id of client.Disputes.Evidences.Get": func(value string) error {
			_, err := client.Disputes.Evidences.Get(
				context.Background(),
				"dispute_id",
				value,
			)
			return err
		},
		"locale of client.Products.Translations.Update": func(value string) error {
			_, err := client.Products.Translations.Update(
				context.Background(),
				"id",
				dodopayments.Locale(value),
				dodopayments.ProductTranslationUpdateParams{},
			)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, value := range []string{"", ".", ".."} {
				path = ""
				if err := call(value); err == nil || path != "" {
					t.Errorf("%q: expected an error and no request, got error %v and a request to %q", value, err, path)
				}
			}
			for value, want := range map[string]string{
				"../a": "..%2Fa", "a/b": "a%2Fb", "a?b=1": "a%3Fb=1", "a#1": "a%231", "50%OFF": "50%25OFF", "...": "...", "a b": "a%20b",
			} {
				path = ""
				_ = call(value)
				if !strings.Contains(path+"/", "/"+want+"/") {
					t.Errorf("%q: expected the path segment %q, got a request to %q", value, want, path)
				}
			}
		})
	}
}

func TestErrorCode(t *testing.T) {
	for body, code := range map[string]string{
		`{"code":"NOT_FOUND","message":"no such product"}`: "NOT_FOUND",
		`{"error":"Unauthorized"}`:                         "",
		`{"code":404}`:                                     "",
		`{"code":null}`:                                    "",
		`["code"]`:                                         "",
		`"code"`:                                           "",
		"Not found":                                        "",
		"":                                                 "",
	} {
		client := dodopayments.NewClient(
			option.WithBaseURL("https://api.example.com"),
			option.WithHTTPClient(&http.Client{
				Transport: &closureTransport{
					fn: func(req *http.Request) (*http.Response, error) {
						return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(body))}, nil
					},
				},
			}),
		)
		err := client.Get(context.Background(), "path", nil, nil)
		var apierr *dodopayments.Error
		if !errors.As(err, &apierr) {
			t.Fatalf("%q: expected an API error, got %v", body, err)
		}
		if apierr.Code != code {
			t.Errorf("%q: expected the code %q, got %q", body, code, apierr.Code)
		}
	}
}

func TestLogsAndDumpsHaveNoCredentials(t *testing.T) {
	var logs bytes.Buffer
	client := dodopayments.NewClient(
		option.WithBaseURL("https://api.example.com"),
		option.WithMaxRetries(0),
		option.WithHeader("Authorization", "Bearer credential"),
		option.WithHeader("Cookie", "session=credential"),
		option.WithDebugLog(log.New(&logs, "", 0)),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					sent, err := io.ReadAll(req.Body)
					if err != nil {
						return nil, err
					}
					if req.Header.Get("Authorization") != "Bearer credential" || !strings.Contains(string(sent), `"subject_token":"credential"`) {
						t.Errorf("the request lost its credentials: %v %s", req.Header, sent)
					}
					return &http.Response{
						StatusCode: http.StatusBadRequest,
						Header:     http.Header{"Content-Type": {"application/json"}, "Set-Cookie": {"session=credential"}},
						Body: io.NopCloser(strings.NewReader(
							`{"access_token": "credential", "secret":"a\"credential", "secrets": {"key": "}credential"}, "headers": {"X-Key": "credential"}, "key": "credential", "message":"response text"}`,
						)),
					}, nil
				},
			},
		}),
	)
	err := client.Post(context.Background(), "path", map[string]any{
		"subject_token": "credential",
		"license_key":   "credential",
		"headers":       map[string]string{"Authorization": "Bearer credential"},
		"name":          "request text",
	}, nil)
	var apierr *dodopayments.Error
	if !errors.As(err, &apierr) {
		t.Fatalf("expected an API error, got %v", err)
	}
	request, response := string(apierr.DumpRequest(true)), string(apierr.DumpResponse(true))
	for name, text := range map[string]string{"log": logs.String(), "request dump": request, "response dump": response} {
		if strings.Contains(text, "credential") {
			t.Errorf("the %s has a credential:\n%s", name, text)
		}
	}
	for text, parts := range map[string][]string{
		request:       {"POST /path", "Authorization: ***\r\n", "request text"},
		response:      {"400 Bad Request", "Set-Cookie: ***\r\n", "response text"},
		logs.String(): {"POST /path", "request text", "400 Bad Request", "response text"},
	} {
		for _, part := range parts {
			if !strings.Contains(text, part) {
				t.Errorf("expected %q in:\n%s", part, text)
			}
		}
	}
}

func TestRequestTimeoutIsRetried(t *testing.T) {
	attempts := 0
	client := dodopayments.NewClient(
		option.WithBaseURL("https://api.example.com"),
		option.WithMaxRetries(2),
		option.WithRequestTimeout(500*time.Millisecond),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					switch attempts {
					case 1:
						<-req.Context().Done()
						return nil, req.Context().Err()
					case 2:
						// This delay is longer than the timeout of one attempt.
						return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After-Ms": {"600"}}, Body: http.NoBody}, nil
					default:
						return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
					}
				},
			},
		}),
	)
	if err := client.Get(context.Background(), "path", nil, nil); err != nil || attempts != 3 {
		t.Errorf("expected 3 attempts and no error, got %d attempts and error %v", attempts, err)
	}
}

func TestRequestTimeoutOfEachAttempt(t *testing.T) {
	attempts := 0
	client := dodopayments.NewClient(
		option.WithBaseURL("https://api.example.com"),
		option.WithMaxRetries(1),
		option.WithRequestTimeout(10*time.Millisecond),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					attempts++
					<-req.Context().Done()
					return nil, req.Context().Err()
				},
			},
		}),
	)
	if err := client.Get(context.Background(), "path", nil, nil); err != context.DeadlineExceeded || attempts != 2 {
		t.Errorf("expected 2 attempts and context.DeadlineExceeded, got %d attempts and error %v", attempts, err)
	}
}

// trackedBody is a response body that records its close.
type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestAnswerDecidesAboutTheRetryWhenTheContextIsOver(t *testing.T) {
	for name, tc := range map[string]struct {
		status   int
		timeout  time.Duration
		cancel   bool
		attempts int
		err      error
	}{
		"200 and the timeout": {http.StatusOK, 10 * time.Millisecond, false, 1, context.DeadlineExceeded},
		"429 and the timeout": {http.StatusTooManyRequests, 10 * time.Millisecond, false, 3, context.DeadlineExceeded},
		"200 and a cancel":    {http.StatusOK, time.Minute, true, 1, context.Canceled},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var bodies []*trackedBody
			client := dodopayments.NewClient(
				option.WithBaseURL("https://api.example.com"),
				option.WithMaxRetries(2),
				option.WithRequestTimeout(tc.timeout),
				option.WithHTTPClient(&http.Client{
					Transport: &closureTransport{
						fn: func(req *http.Request) (*http.Response, error) {
							bodies = append(bodies, &trackedBody{Reader: strings.NewReader("{}")})
							return &http.Response{
								StatusCode: tc.status,
								Header:     http.Header{"Content-Type": {"application/json"}, "Retry-After-Ms": {"0"}},
								Body:       bodies[len(bodies)-1],
							}, nil
						},
					},
				}),
				option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
					res, err := next(req)
					if tc.cancel {
						cancel()
					}
					<-req.Context().Done()
					return res, err
				}),
			)
			if err := client.Post(ctx, "path", map[string]string{"name": "value"}, nil); err != tc.err || len(bodies) != tc.attempts {
				t.Errorf("expected %d attempts and error %v, got %d attempts and error %v", tc.attempts, tc.err, len(bodies), err)
			}
			for i, body := range bodies {
				if !body.closed {
					t.Errorf("the response body of attempt %d is open", i+1)
				}
			}
		})
	}
}

// nextPageCalls has one call for each pagination style. It gets the first page, and returns the call for the next one.
var nextPageCalls = map[string]func(ctx context.Context, client *dodopayments.Client) (nextPage func() error, err error){
	"client.Payments.List": func(ctx context.Context, client *dodopayments.Client) (func() error, error) {
		page, err := client.Payments.List(ctx, dodopayments.PaymentListParams{})
		return func() error {
			_, err := page.GetNextPage()
			return err
		}, err
	},
	"client.Webhooks.List": func(ctx context.Context, client *dodopayments.Client) (func() error, error) {
		page, err := client.Webhooks.List(ctx, dodopayments.WebhookListParams{})
		return func() error {
			_, err := page.GetNextPage()
			return err
		}, err
	},
	"client.AuditLogs.List": func(ctx context.Context, client *dodopayments.Client) (func() error, error) {
		page, err := client.AuditLogs.List(ctx, dodopayments.AuditLogListParams{})
		return func() error {
			_, err := page.GetNextPage()
			return err
		}, err
	},
}

func pageResponse() *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"items":[{}],"data":[{}],"iterator":"next","next_cursor":"next"}`)),
	}
}

func TestNextPageStopsWhenTheContextIsCanceled(t *testing.T) {
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(*http.Request) (*http.Response, error) { return pageResponse(), nil },
			},
		}),
	)
	for name, list := range nextPageCalls {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			nextPage, err := list(ctx, client)
			if err != nil {
				t.Fatalf("first page: %v", err)
			}
			if err := nextPage(); err != nil {
				t.Errorf("next page: %v", err)
			}
			cancel()
			if err := nextPage(); !errors.Is(err, context.Canceled) {
				t.Errorf("expected context.Canceled after the cancel, got %v", err)
			}
		})
	}
}

// httpClientFunc is a custom HTTP client that is not an [*http.Client].
type httpClientFunc func(req *http.Request) (*http.Response, error)

func (f httpClientFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestNextPageUsesTheCustomHTTPClient(t *testing.T) {
	requests := 0
	client := dodopayments.NewClient(
		option.WithBearerToken("My Bearer Token"),
		option.WithBaseURL("http://127.0.0.1:0"),
		option.WithMaxRetries(0),
		option.WithHTTPClient(httpClientFunc(func(*http.Request) (*http.Response, error) {
			requests++
			return pageResponse(), nil
		})),
	)
	for name, list := range nextPageCalls {
		t.Run(name, func(t *testing.T) {
			requests = 0
			nextPage, err := list(context.Background(), client)
			if err != nil {
				t.Fatalf("first page: %v", err)
			}
			if err := nextPage(); err != nil || requests != 2 {
				t.Errorf("expected 2 requests to the custom client and no error, got %d requests and error %v", requests, err)
			}
		})
	}
}
