package momentum

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"corne.dev/boilerplates/go_momentum/app"
	"corne.dev/boilerplates/go_momentum/app/constants"
	"github.com/cespare/xxhash/v2"
)

const HMRPreamble template.HTML = `
<script type="module">
	import RefreshRuntime from '/assets/@react-refresh'
	RefreshRuntime.injectIntoGlobalHook(window)
	window.$RefreshReg$ = () => { }
	window.$RefreshSig$ = () => (type) => type
	window.__vite_plugin_react_preamble_installed__ = true
</script>`

const HMRClient template.HTML = `<script type="module" src="/assets/@vite/client"></script>`

// ###################################################
// # Global reference to the default Momentum instance
// ###################################################
var GlobalMomentum *Momentum

type ErrorResponder func(http.ResponseWriter, *http.Request, error)
type GlobalStateAggregator func(r *http.Request) GlobalState
type GlobalState map[string]any

type Momentum struct {
	errorResponder           ErrorResponder
	globalStateAggregator    GlobalStateAggregator
	indexTemplate            *template.Template
	makeGlobalAfterInit      bool
	alwaysIncludeGlobalState bool
}

type IndexPageProps struct {
	Environment app.Environment
	AppName     string
	PageData    template.JS
	HMRClient   template.HTML
	HMRPreamble template.HTML
}

func NewMomentum(options ...MomentumOption) (*Momentum, error) {
	m := &Momentum{
		errorResponder:        DefaultErrorResponder,
		globalStateAggregator: DefaultGlobalStateAggregator,
	}

	for _, option := range options {
		if err := option(m); err != nil {
			return m, err
		}
	}

	if m.indexTemplate == nil {
		var err error
		if m.indexTemplate, err = GetDefaultIndexTemplate(); err != nil {
			return m, err
		}
	}

	if m.makeGlobalAfterInit {
		m.MakeGlobal()
	}

	return m, nil
}

func (m *Momentum) MakeGlobal() {
	GlobalMomentum = m
}

func (m *Momentum) Render(w http.ResponseWriter, r *http.Request, title, component string, props any) {
	response := m.BuildResponse(r, title, component, props)
	jsonResponse := bytes.NewBuffer([]byte{})
	if err := json.NewEncoder(jsonResponse).Encode(response); err != nil {
		m.errorResponder(w, r, err)
		return
	}

	w.Header().Set("X-Momentum-Version", "1.0")

	if r.Header.Get("X-Momentum") == "true" || m.indexTemplate == nil {
		w.Header().Add("Content-Type", "application/json")
		if _, err := w.Write([]byte(jsonResponse.Bytes())); err != nil {
			m.errorResponder(w, r, err)
			return
		}

		return
	}

	pageProps := IndexPageProps{
		AppName:     constants.AppName,
		Environment: app.GetConfiguration().Environment,
		PageData:    template.JS(jsonResponse.String()),
		HMRClient:   HMRClient,
		HMRPreamble: HMRPreamble,
	}

	if pageProps.Environment != app.DevelopmentEnvironment {
		pageProps.HMRPreamble = template.HTML("")
		pageProps.HMRClient = template.HTML("")
	}

	w.Header().Set("Content-Type", "text/html")
	if err := m.indexTemplate.Execute(w, pageProps); err != nil {
		m.errorResponder(w, r, err)
	}
}

func (m *Momentum) BuildResponse(r *http.Request, title, component string, props any) map[string]any {
	response := map[string]interface{}{
		"component": component,
		"props":     props,
		"title":     title,
	}

	globalState := m.globalStateAggregator(r)
	globalStateHash := m.Hash(globalState)

	// ##################################################
	//                Check provided hash
	// if no hash provided or the current state hash
	// does not match the provided one, we include the
	// global state in the response, otherwise its omitted
	// ##################################################
	hash := r.Header.Get("X-Momentum-State")
	if m.alwaysIncludeGlobalState || hash == "" || hash != globalStateHash {
		response["state"] = globalState
		response["sSig"] = globalStateHash
	}

	return response
}

func (m *Momentum) Hash(value any) string {
	var buf bytes.Buffer

	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(value); err != nil {
		// Fallback for unsupported types
		return fmt.Sprintf("%x", xxhash.Sum64String(fmt.Sprintf("%v", value)))
	}

	hash := xxhash.Sum64(buf.Bytes())

	return fmt.Sprintf("%x", hash)
}
