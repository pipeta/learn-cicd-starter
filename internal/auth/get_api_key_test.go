package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := map[string]struct {
		header  string
		want    string
		wantErr bool
	}{
		"clave valida":       {header: "ApiKey mi-clave-123", want: "mi-clave-123", wantErr: false},
		"sin header":         {header: "", want: "", wantErr: true},
		"prefijo incorrecto": {header: "Bearer mi-clave-123", want: "", wantErr: true},
		"falta la clave":     {header: "ApiKey", want: "", wantErr: true},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			headers := http.Header{}
			if tc.header != "" {
				headers.Set("Authorization", tc.header)
			}

			got, err := GetAPIKey(headers)

			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
