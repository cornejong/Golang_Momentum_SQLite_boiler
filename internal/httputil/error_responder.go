package httputil

import (
	"fmt"
	"net/http"
)

type ErrorResponder func(http.ResponseWriter, *http.Request, error)
type RichUiErrorLink struct {
	Title  string
	Target string
}
type RichUiError interface {
	Parent() RichUiError
	Code() int
	Title() string
	Message() string
	Links() []RichUiErrorLink
}

type richUiError struct {
	parent  RichUiError
	code    int
	title   string
	message string
	links   []RichUiErrorLink
}

func NewRichUiError(code int, title string, message string, links ...RichUiErrorLink) richUiError {
	return richUiError{
		code:    code,
		title:   title,
		message: message,
		links:   links,
	}
}

func WrapRichUiError(parent RichUiError, code int, title string, message string, links ...RichUiErrorLink) richUiError {
	return richUiError{
		parent:  parent,
		code:    code,
		title:   title,
		message: message,
		links:   links,
	}
}

func (err richUiError) Parent() RichUiError {
	return err.parent
}
func (err richUiError) Code() int {
	return err.code
}
func (err richUiError) Title() string {
	return err.title
}
func (err richUiError) Message() string {
	return err.message
}

func (err richUiError) Links() []RichUiErrorLink {
	return err.links
}

func DefaultErrorResponder(w http.ResponseWriter, r *http.Request, err error) {
	var uiError RichUiError
	var ok bool

	if uiError, ok = err.(RichUiError); !ok {
		// TODO: unwrap the passed error and rebuild the structure
		uiError = richUiError{
			code:    500,
			title:   "Internal Server Error",
			message: err.Error(),
		}
	}

	page := []byte(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>` + uiError.Title() + `</title>
	<style>
@import 'https://fonts.googleapis.com/css?family=VT323';
:root {
    --bg-color: #0414a7;
    --text-color: #aaaaaa;
    --link-color: #e0e2f4;
}
a,body,h1,h2,h3,h4,p{color:var(--link-color)}body,p{font:20px/1.25rem VT323,monospace}h1{font:2.75rem/1.05em VT323,monospace}h2{font:2.25rem/1.25em VT323,monospace}h3{font:lighter 1.5rem/1.25em VT323,monospace}h4{font:lighter 1.125rem/1.2222222em VT323,monospace}body{background:var(--bg-color)}.container{width:90%;margin:auto;max-width:640px}.bsod{padding-top:10%}.bsod .neg{text-align:center;color:#0414a7}.bsod .neg .bg{background:var(--text-color);padding:0 15px 2px 13px}.bsod .title{margin-bottom:50px}.bsod .nav{margin-top:35px;text-align:center}.bsod .nav .link{text-decoration:none;padding:0 9px 2px 8px}.bsod .nav .link:focus,.bsod .nav .link:hover{background:var(--text-color);color:var(--bg-color)}
	</style>
</head>
<body>
	<main class="bsod container">
		<h1 class="neg title"><span class="bg">` + uiError.Title() + ` - ` + fmt.Sprintf("%d", uiError.Code()) + `</span></h1>
		<p>An error has occurred:</p>
		<p># ` + uiError.Message() + `</p>
		<nav class="nav" hidden>
			<a href="#" class="link">index</a>&nbsp;|&nbsp;<a href="#" class="link">webmaster</a>
		</nav>
	</main>
</body>
</html>`)

	w.WriteHeader(500)
	w.Write(page)
}
