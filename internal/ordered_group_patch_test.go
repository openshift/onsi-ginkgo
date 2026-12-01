package internal_test

import (
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/internal"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"
)

var _ = Describe("the OrderedGroup() decorator", func() {
	var dt *types.DeprecationTracker
	var cl types.CodeLocation
	body := func() {}

	BeforeEach(func() {
		dt = types.NewDeprecationTracker()
		cl = types.NewCodeLocation(0)
	})

	It("implies Ordered and adds the OrderedGroup label", func() {
		node, errors := internal.NewNode(dt, ntCon, "", body, OrderedGroup())
		Ω(errors).Should(BeEmpty())
		Ω(node.MarkedOrdered).Should(BeTrue())
		Ω(node.Labels).Should(ConsistOf(OrderedGroupLabel))
	})

	It("is rejected on an It", func() {
		node, errors := internal.NewNode(dt, ntIt, "not even Its", body, cl, OrderedGroup())
		Ω(node).Should(BeZero())
		Ω(errors).Should(ConsistOf(types.GinkgoErrors.InvalidDecoratorForNodeType(cl, ntIt, "Ordered")))
	})

	It("returns a new slice on each call", func() {
		first := OrderedGroup()
		first[0] = Serial
		Ω(OrderedGroup()).Should(Equal([]any{Ordered, Label(OrderedGroupLabel)}))
	})

	It("fails tree construction when passed without being called", func() {
		node, errors := internal.NewNode(dt, ntCon, "", cl, OrderedGroup)
		Ω(node).Should(BeZero())
		Ω(errors).Should(ConsistOf(types.GinkgoErrors.InvalidBodyTypeForContainer(reflect.TypeOf(OrderedGroup), cl, ntCon)))
	})
})
