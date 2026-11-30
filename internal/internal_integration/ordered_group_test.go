package internal_integration_test

import (
	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/internal"
	. "github.com/onsi/ginkgo/v2/internal/test_helpers"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"
)

var _ = Describe("RunSpecGroup with OrderedGroup() containers", func() {
	runGroup := func(callback func(), pick func(spec types.TestSpec) bool) types.Report {
		suite := internal.NewSuite()
		WithSuite(suite, func() {
			callback()
			Ω(suite.BuildTree()).Should(Succeed())
			var specs []types.TestSpec
			suite.WalkTests(func(_ string, spec types.TestSpec) {
				if pick(spec) {
					specs = append(specs, spec)
				}
			})
			suite.RunSpecGroup(specs, Label("TopLevelLabel"), "OrderedGroup suite", "/path/to/suite", failer, writer, conf, types.ReporterConfig{})
		})
		return suite.GetReport()
	}
	all := func(types.TestSpec) bool { return true }

	It("runs BeforeAll/AfterAll once and specs in definition order", func() {
		runGroup(func() {
			Describe("group", OrderedGroup(), func() {
				BeforeAll(rt.T("BA"))
				AfterAll(rt.T("AA"))
				It("A", rt.T("A"))
				It("B", rt.T("B"))
				It("C", rt.T("C"))
			})
		}, all)
		Ω(rt).Should(HaveTracked("BA", "A", "B", "C", "AA"))
	})

	It("runs members in definition order even when passed in reverse", func() {
		suite := internal.NewSuite()
		WithSuite(suite, func() {
			Describe("group", OrderedGroup(), func() {
				BeforeAll(rt.T("BA"))
				AfterAll(rt.T("AA"))
				It("A", rt.T("A"))
				It("B", rt.T("B"))
				It("C", rt.T("C"))
			})
			Ω(suite.BuildTree()).Should(Succeed())
			var specs []types.TestSpec
			suite.WalkTests(func(_ string, spec types.TestSpec) {
				specs = append([]types.TestSpec{spec}, specs...)
			})
			conf.RandomizeAllSpecs = true
			suite.RunSpecGroup(specs, Label("TopLevelLabel"), "OrderedGroup suite", "/path/to/suite", failer, writer, conf, types.ReporterConfig{})
		})
		Ω(rt).Should(HaveTracked("BA", "A", "B", "C", "AA"))
	})

	It("skips the specs following a failure", func() {
		report := runGroup(func() {
			Describe("group", OrderedGroup(), func() {
				BeforeAll(rt.T("BA"))
				AfterAll(rt.T("AA"))
				It("A", rt.T("A"))
				It("B", rt.T("B", func() { F("boom") }))
				It("C", rt.T("C"))
			})
		}, all)
		Ω(rt).Should(HaveTracked("BA", "A", "B", "AA"))
		states := map[string]types.SpecState{}
		for _, r := range report.SpecReports.WithLeafNodeType(types.NodeTypeIt) {
			states[r.FullText()] = r.State
		}
		Ω(states).Should(Equal(map[string]types.SpecState{
			"group A": types.SpecStatePassed,
			"group B": types.SpecStateFailed,
			"group C": types.SpecStateSkipped,
		}))
	})

	It("runs only the requested members together", func() {
		runGroup(func() {
			Describe("group", OrderedGroup(), func() {
				BeforeAll(rt.T("BA"))
				It("A", rt.T("A"))
				It("B", rt.T("B"))
				It("C", rt.T("C"))
			})
		}, func(spec types.TestSpec) bool { return spec.Text() != "group B" })
		Ω(rt).Should(HaveTracked("BA", "A", "C"))
	})

	It("assigns distinct IDs to groups declared from the same helper", func() {
		defineGroup := func(name string) {
			Describe(name, OrderedGroup(), func() {
				It("A", func() {})
				It("B", func() {})
			})
		}
		suite := internal.NewSuite()
		ids := map[string]map[uint]bool{}
		WithSuite(suite, func() {
			defineGroup("g1")
			defineGroup("g2")
			Ω(suite.BuildTree()).Should(Succeed())
			suite.WalkTests(func(_ string, spec types.TestSpec) {
				info, ok := spec.OrderedContainer()
				Ω(ok).Should(BeTrue())
				if ids[info.Text] == nil {
					ids[info.Text] = map[uint]bool{}
				}
				ids[info.Text][info.ID] = true
			})
		})
		Ω(ids).Should(HaveLen(2))
		Ω(ids["g1"]).Should(HaveLen(1))
		Ω(ids["g2"]).Should(HaveLen(1))
		Ω(ids["g1"]).ShouldNot(Equal(ids["g2"]))
	})
})
