<p align="center"><img src="https://docs.katcha.eu/brand/favicon.svg" height="100px"></p>



Katcha
=====================
Katcha library implementation in Golang to verify captcha.

## [Guide](https://docs.katcha.eu/)

### Installation

```
go get -u github.com/KatchaLabs/katcha-go
```

### Usage

Register on [Katcha](https://docs.katcha.eu/), create website and get your own SiteKey and SecretKey

```go
website := katcha.NewWebsite("YOUR_SITE_KEY", "YOUR_SECRET_KEY")
//'katcha-token' is created for each captcha
//After you put captcha widget in your website, you can get 'katcha-token' from form
result, err := website.Verify("katcha-token")
if err != nil {
// error in sending or receiving API request
// handle error
}
if !result.Success {
// captcha not verified
// can see result.ErrorCodes to find what's wrong
// throw specific error
}
// it's ok
```

#### Use in middleware:

```go
package main

import (
	"net/http"

	"github.com/KatchaLabs/katcha-go"
)

var website *katcha.Website

func main() {
	website = katcha.NewWebsite("YOUR_SITE_KEY", "YOUR_SECRET_KEY")

	myHandler := http.HandlerFunc(handler)
	http.Handle("/", verifyCaptcha(myHandler))
	http.ListenAndServe(":8000", nil)
}

func handler(w http.ResponseWriter, r *http.Request) {
	// handle request
}

func verifyCaptcha(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		response := r.FormValue("katcha-token")
		result, err := website.Verify(response)
		if err != nil {
			// error in sending or receiving API request
			// handle error
		}
		if !result.Success {
			// captcha not verified
			// can see result.ErrorCodes to find what's wrong
			// throw specific error
			return
		}
		// it's ok
		next.ServeHTTP(w, r)
	})
}
```

you can set `timeout` for verify request:

```go
website := katcha.NewWebsite("YOUR_SITE_KEY", "YOUR_SECRET_KEY")
website.SetTimeout(1*time.Second)
result, err := website.Verify("katcha-token") // returns "context deadline" error if it takes more than 1 second
```