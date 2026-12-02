package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func withCEPProviders(t *testing.T, brasilHandler, awesomeHandler, viaHandler http.HandlerFunc) {
	t.Helper()
	brasilSrv := httptest.NewServer(brasilHandler)
	awesomeSrv := httptest.NewServer(awesomeHandler)
	viaSrv := httptest.NewServer(viaHandler)

	origBrasil := brasilAPICEPBaseURL
	origAwesome := awesomeAPICEPBaseURL
	origVia := viaCEPBaseURL

	brasilAPICEPBaseURL = brasilSrv.URL + "/"
	awesomeAPICEPBaseURL = awesomeSrv.URL + "/"
	viaCEPBaseURL = viaSrv.URL + "/"

	t.Cleanup(func() {
		brasilAPICEPBaseURL = origBrasil
		awesomeAPICEPBaseURL = origAwesome
		viaCEPBaseURL = origVia
		brasilSrv.Close()
		awesomeSrv.Close()
		viaSrv.Close()
	})
}

func TestLookupCEPFallback(t *testing.T) {
	api := &API{}

	t.Run("usa BrasilAPI quando retorna coordenadas", func(t *testing.T) {
		awesomeCalled := false
		withCEPProviders(t,
			func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"cep":"12509510","location":{"coordinates":{"latitude":"-22.8080","longitude":"-45.1942"}}}`))
			},
			func(w http.ResponseWriter, _ *http.Request) {
				awesomeCalled = true
				w.WriteHeader(http.StatusInternalServerError)
			},
			func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
		)

		coords, err := api.lookupCEP(context.Background(), "12509-510")
		if err != nil {
			t.Fatalf("lookupCEP() error = %v", err)
		}
		if coords.Latitude == nil || coords.Longitude == nil || *coords.Latitude != -22.8080 || *coords.Longitude != -45.1942 {
			t.Fatalf("unexpected coordinates: %#v", coords)
		}
		if awesomeCalled {
			t.Fatal("não deveria chamar AwesomeAPI quando BrasilAPI retornou coordenadas")
		}
	})

	t.Run("faz fallback para AwesomeAPI quando BrasilAPI retorna 404", func(t *testing.T) {
		withCEPProviders(t,
			func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"name":"CepPromiseError"}`))
			},
			func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"cep":"12509510","lat":"-22.8080266","lng":"-45.1942201"}`))
			},
			func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
		)

		coords, err := api.lookupCEP(context.Background(), "12509510")
		if err != nil {
			t.Fatalf("lookupCEP() error = %v", err)
		}
		if coords.Latitude == nil || coords.Longitude == nil || *coords.Latitude != -22.8080266 || *coords.Longitude != -45.1942201 {
			t.Fatalf("unexpected coordinates: %#v", coords)
		}
	})

	t.Run("faz fallback para ViaCEP quando BrasilAPI e AwesomeAPI falham", func(t *testing.T) {
		withCEPProviders(t,
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
			func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"cep":"12509-510","logradouro":"Rua Jossei Toda"}`))
			},
		)

		coords, err := api.lookupCEP(context.Background(), "12509510")
		if err != nil {
			t.Fatalf("lookupCEP() error = %v", err)
		}
		if coords.Latitude != nil || coords.Longitude != nil {
			t.Fatalf("expected nil coordinates from ViaCEP, got %#v", coords)
		}
	})

	t.Run("rejeita CEP inexistente em todos os provedores", func(t *testing.T) {
		withCEPProviders(t,
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) },
			func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"erro": true}`))
			},
		)

		if _, err := api.lookupCEP(context.Background(), "00000000"); err == nil {
			t.Fatal("expected error for nonexistent CEP")
		}
	})

	t.Run("rejeita formato inválido", func(t *testing.T) {
		if _, err := api.lookupCEP(context.Background(), "123"); err == nil {
			t.Fatal("expected error for malformed CEP")
		}
	})
}
