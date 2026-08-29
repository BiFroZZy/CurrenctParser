// internal/parser/parser_mock_test.go
package parser

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"parser/internal/parser/mocks"
)

func TestParser_GetData_WithMock(t *testing.T) {
	tests := []struct {
		name         string
		responseBody string
		statusCode   int
		mockError    error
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
			mockError:  nil,
			wantRates: []string{"USD:1.0000", "EUR:0.8500"},
			wantErr: false,
		},
		{
			name:         "invalid JSON",
			responseBody: `not json`,
			statusCode:   http.StatusOK,
			mockError:    nil,
			wantErr:      true,
		},
		{
			name:         "server error",
			responseBody: `{"error": "internal error"}`,
			statusCode:   http.StatusInternalServerError,
			mockError:    nil,
			wantErr:      true,
		},
		{
			name:         "network error",
			responseBody: "",
			statusCode:   0,
			mockError:    errors.New("connection refused"),
			wantErr:      true,
		}, // тест-кейсы с моками
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mockClient := mocks.NewMockHTTPClient(t)
			if test.mockError != nil {
				mockClient.EXPECT().Do(mock.Anything).Return(nil, test.mockError)
			}else{
			mockClient.EXPECT().Do(mock.Anything).Return(&http.Response{
						StatusCode: test.statusCode,
						Body:       io.NopCloser(strings.NewReader(test.responseBody)), // тут чисто идет проверка на ошибку, если есть то mockErr = err и тд 
					}, nil,
				)
			}
			prs := NewParserWithClient(mockClient, "https://test-api.com") // создали парсер чисто для моков
			rates, err := prs.GetData(context.Background())

			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.ElementsMatch(t, test.wantRates, rates)
		})
	}
}