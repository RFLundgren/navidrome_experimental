package artwork

import (
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A kind that is queued but in no drain pool is never resolved, and nothing reports it.
var _ = Describe("drain pools", func() {
	It("cover every kind that can be queued", func() {
		drained := slices.Concat(localDrainKinds, externalDrainKinds)
		for _, kind := range RefreshableKinds {
			Expect(drained).To(ContainElement(kind.Prefix()), kind.String())
		}
	})
})
