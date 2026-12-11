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

var _ = Describe("spec.OrderedContainer()", func() {
	It("returns the info for specs in an OrderedGroup container", func() {
		group := N(ntCon, "group", OrderedGroup())
		spec := S(N(ntCon, "outer"), group, N(ntCon, "inner"), N(ntIt, "it"))
		info, ok := spec.OrderedContainer()
		Ω(ok).Should(BeTrue())
		Ω(info.ID).Should(Equal(group.ID))
		Ω(info.Text).Should(Equal("outer group"))
		Ω(info.MarkedOrderedGroup).Should(BeTrue())
	})

	It("returns MarkedOrderedGroup false for plain Ordered containers", func() {
		group := N(ntCon, "group", Ordered)
		info, ok := S(group, N(ntIt, "it")).OrderedContainer()
		Ω(ok).Should(BeTrue())
		Ω(info.ID).Should(Equal(group.ID))
		Ω(info.MarkedOrderedGroup).Should(BeFalse())
	})

	It("returns false outside Ordered containers", func() {
		_, ok := S(N(ntCon, "group"), N(ntIt, "it")).OrderedContainer()
		Ω(ok).Should(BeFalse())
	})

	It("returns distinct IDs for groups declared by the same helper", func() {
		// Both containers share a code location, so only the node ID tells them apart.
		newGroup := func(text string) internal.Node { return N(ntCon, text, OrderedGroup()) }
		first, _ := S(newGroup("g"), N(ntIt, "it")).OrderedContainer()
		second, _ := S(newGroup("g"), N(ntIt, "it")).OrderedContainer()
		Ω(first.ID).ShouldNot(Equal(second.ID))
	})

	It("returns MarkedOrderedGroup false when the label is only on a nested container", func() {
		spec := S(N(ntCon, "outer", Ordered), N(ntCon, "inner", OrderedGroup()), N(ntIt, "it"))
		info, ok := spec.OrderedContainer()
		Ω(ok).Should(BeTrue())
		Ω(info.MarkedOrderedGroup).Should(BeFalse())
	})
})

var _ = Describe("spec leaf identity", func() {
	It("locates and annotates the It when a teardown follows it", func() {
		leaf := N(ntIt, "step")
		leaf.CodeLocation = types.CodeLocation{FileName: "example.go", LineNumber: 23}
		spec := S(N(ntCon, "group"), leaf, N(types.NodeTypeAfterAll))
		Ω(spec.LeafNodeLocation()).Should(Equal(leaf.CodeLocation))
		spec.AppendText(" [Serial]")
		Ω(spec.FirstNodeWithType(ntIt).Text).Should(Equal("step [Serial]"))
		Ω(spec.Text()).Should(Equal("group step [Serial]"))
	})
})
