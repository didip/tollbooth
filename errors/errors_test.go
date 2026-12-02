package errors

import "testing"

func TestError(t *testing.T) {
	errs := HTTPError{"blah", 429}
	if errs.Error() != "429: blah" {
		t.Errorf("Unable to print Error(). Value: %v", errs.Error())
	}
}
