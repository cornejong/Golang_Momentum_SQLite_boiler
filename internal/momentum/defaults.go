package momentum

import (
	"html/template"
	"net/http"
)

func DefaultGlobalStateAggregator(r *http.Request) GlobalState {
	return GlobalState{}
}

func GetDefaultIndexTemplate() (*template.Template, error) {
	indexTemplate, err := template.New("indexTemplate").Parse(`
<!DOCTYPE html>
<html lang="nl">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <meta name="titleFormat" content="{title} | {{.AppName}}" />
    <title>Momentum</title>
    
    {{.HMRClient}}
    {{.HMRPreamble}}
</head>
<body>
  <div id="app" style="height: 100%"></div>
  <script id="momentum-page-data" type="application/json">{{.PageData}}</script>
  <script type="module" src="/static/dist/_js/Main.js"></script>
</body>
</html>`)

	if err != nil {
		return nil, err
	}

	return indexTemplate, nil
}

func DefaultErrorResponder(w http.ResponseWriter, r *http.Request, err error) {
	page := []byte(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Error</title>
	<style>
@import 'https://fonts.googleapis.com/css?family=VT323';
body,
h1,
h2,
h3,
h4,
p,
a {
  color: #e0e2f4;
}

body,
p {
  font: normal 20px/1.25rem "VT323", monospace;
}

h1 {
  font: normal 2.75rem/1.05em "VT323", monospace;
}

h2 {
  font: normal 2.25rem/1.25em "VT323", monospace;
}

h3 {
  font: lighter 1.5rem/1.25em "VT323", monospace;
}

h4 {
  font: lighter 1.125rem/1.2222222em "VT323", monospace;
}

body {
  background: #0414a7;
}

.container {
  width: 90%;
  margin: auto;
  max-width: 640px;
}

.bsod {
  padding-top: 10%;
}
.bsod .neg {
  text-align: center;
  color: #0414a7;
}
.bsod .neg .bg {
  background: #aaaaaa;
  padding: 0 15px 2px 13px;
}
.bsod .title {
  margin-bottom: 50px;
}
.bsod .nav {
  margin-top: 35px;
  text-align: center;
}
.bsod .nav .link {
  text-decoration: none;
  padding: 0 9px 2px 8px;
}
.bsod .nav .link:hover, .bsod .nav .link:focus {
  background: #aaaaaa;
  color: #0414a7;
}
	</style>
</head>
<body>
	<main class="bsod container">
		<h1 class="neg title"><span class="bg">Error - 500</span></h1>
		<p>An error has occured:</p>
		<p># ` + err.Error() + `</p>
		<nav class="nav" hidden>
			<a href="#" class="link">index</a>&nbsp;|&nbsp;<a href="#" class="link">webmaster</a>
		</nav>
	</main>
</body>
</html>`)

	w.WriteHeader(500)
	w.Write(page)
}
