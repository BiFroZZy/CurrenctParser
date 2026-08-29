package parser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetData(t *testing.T) {
	tests := []struct {
		name         string
		responseBody string
		statusCode   int
		wantRates    []string
		wantErr      bool
	}{
		{
			name: "successful parse",
			responseBody: `{
				"conversion_rates": {
					"USD": 1.0,
					"EUR": 0.85
				}
			}`,
			statusCode: http.StatusOK,
			wantRates: []string{"USD:1.0000", "EUR:0.8500"},
			wantErr: false,
		},
		{
			name:         "invalid JSON",
			responseBody: `not json`,
			statusCode:   http.StatusOK,
			wantErr:      true,
		},
		{
			name:         "empty conversion",
			responseBody: `{"conversion_rates": {}}`,
			statusCode:   http.StatusOK,
			wantRates:    []string{},
			wantErr:      false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.statusCode)
				w.Write([]byte(test.responseBody))
			}))
			defer server.Close()

			prs := CreateParser(server.URL)
			rates, err := prs.GetData(context.Background())

			if test.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)

			sort.Strings(rates)
			sort.Strings(test.wantRates)
			assert.Equal(t, test.wantRates, rates)
		})
	}
}
