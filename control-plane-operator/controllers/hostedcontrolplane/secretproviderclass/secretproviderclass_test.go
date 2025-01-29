package secretproviderclass

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestFormatSecretProviderClassObject(t *testing.T) {
	testCases := []struct {
		name           string
		certName       string
		objectEncoding string
		expected       string
	}{
		{
			name:           "default",
			certName:       "cert",
			objectEncoding: "base64",
			expected: `
array:
  - |
    objectName: cert
    objectType: secret
    objectEncoding: base64
`,
		},
		{
			name:           "default",
			certName:       "cert",
			objectEncoding: "utf-8",
			expected: `
array:
  - |
    objectName: cert
    objectType: secret
    objectEncoding: utf-8
`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGomegaWithT(t)

			actual := formatSecretProviderClassObject(tc.certName, tc.objectEncoding)
			g.Expect(actual).To(Equal(tc.expected))
		})
	}
}
