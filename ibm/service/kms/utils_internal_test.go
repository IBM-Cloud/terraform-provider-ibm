package kms

import "testing"

func TestPrivateKMSURL(t *testing.T) {
	tests := map[string]string{
		"https://us-south.kms.cloud.ibm.com":                 "https://private.us-south.kms.cloud.ibm.com",
		"https://au-syd.kms.cloud.ibm.com":                   "https://private.au-syd.kms.cloud.ibm.com",
		"https://private.us-south.kms.cloud.ibm.com":         "https://private.us-south.kms.cloud.ibm.com",
		"https://qa.private.us-south.kms.test.cloud.ibm.com": "https://qa.private.us-south.kms.test.cloud.ibm.com",
		"https://localhost:8080":                             "https://localhost:8080",
	}
	for in, want := range tests {
		got, err := privateKMSURL(in)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", in, err)
		}
		if got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}
