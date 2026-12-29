package main

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestIsFatalServerError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "no error", want: false},
		{name: "graceful shutdown", err: http.ErrServerClosed, want: false},
		{name: "wrapped graceful shutdown", err: fmt.Errorf("serve: %w", http.ErrServerClosed), want: false},
		{name: "listen failure", err: errors.New("listen failure"), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isFatalServerError(tt.err); got != tt.want {
				t.Errorf("isFatalServerError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
