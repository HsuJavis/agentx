package retry

import "testing"

func TestClassify(t *testing.T) {
	tests := []struct {
		code int
		want ErrorKind
	}{
		{200, ErrorPermanent},
		{400, ErrorPermanent},
		{401, ErrorPermanent},
		{403, ErrorPermanent},
		{404, ErrorPermanent},
		{408, ErrorRetryable},
		{409, ErrorRetryable},
		{429, ErrorRetryable},
		{500, ErrorRetryable},
		{502, ErrorRetryable},
		{503, ErrorRetryable},
		{504, ErrorRetryable},
		{529, ErrorRetryable},
	}

	for _, tt := range tests {
		got := Classify(tt.code)
		if got != tt.want {
			t.Errorf("Classify(%d) = %d, want %d", tt.code, got, tt.want)
		}
	}
}
