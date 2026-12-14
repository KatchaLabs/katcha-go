# Katcha Verification Example

this example is an HTTP server that serves a html form with a captcha and test the verification.

## [Guide](https://docs.katcha.eu/)
### Installation
```shell
go get -u github.com/KatchaLabs/katcha-go
cd $GOPATH/src/github.com/KatchaLabs/katcha-go
go build example.go
```
or
```shell
cd katcha-go/examples
go build example.go
```

### Run
```shell
./example <siteKey> <secretKey>
```

Now visit http://localhost:9876 on browser.

Note: you must add `localhost` to your website domains.