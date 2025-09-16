package momentum

import (
	"html/template"
)

type MomentumOption func(*Momentum) error

func WithGlobalStateAggregator(aggregator GlobalStateAggregator) MomentumOption {
	return func(m *Momentum) error {
		m.globalStateAggregator = aggregator
		return nil
	}
}

func WithIndexTemplate(t *template.Template) MomentumOption {
	return func(m *Momentum) error {
		m.indexTemplate = t
		return nil
	}
}

func WithErrorResponder(responder ErrorResponder) MomentumOption {
	return func(m *Momentum) error {
		m.errorResponder = responder
		return nil
	}
}

func AsGlobalInstance() MomentumOption {
	return func(m *Momentum) error {
		m.makeGlobalAfterInit = true
		return nil
	}
}

func AlwaysIncludeGlobalState() MomentumOption {
	return func(m *Momentum) error {
		m.alwaysIncludeGlobalState = true
		return nil
	}
}
