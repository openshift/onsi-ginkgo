package internal_integration_test

import (
	"slices"
	"time"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/internal"
	. "github.com/onsi/ginkgo/v2/internal/test_helpers"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"
)

var _ = Describe("RunSpecGroup with OrderedGroup() containers", func() {
	// runGroup builds a fresh suite from define, lets selectSpecs choose and order the specs passed to
	// RunSpecGroup (from the specs in definition order), runs them and returns the report.
	runGroup := func(define func(), selectSpecs func([]types.TestSpec) []types.TestSpec) types.Report {
		suite := internal.NewSuite()
		WithSuite(suite, func() {
			define()
			Ω(suite.BuildTree()).Should(Succeed())
			var specs []types.TestSpec
			suite.WalkTests(func(_ string, spec types.TestSpec) { specs = append(specs, spec) })
			suite.RunSpecGroup(selectSpecs(specs), Label("TopLevelLabel"), "OrderedGroup suite", "/path/to/suite", failer, writer, conf, types.ReporterConfig{})
		})
		return suite.GetReport()
	}
	all := func(specs []types.TestSpec) []types.TestSpec { return specs }
	reversed := func(specs []types.TestSpec) []types.TestSpec { slices.Reverse(specs); return specs }
	without := func(text string) func([]types.TestSpec) []types.TestSpec {
		return func(specs []types.TestSpec) []types.TestSpec {
			return slices.DeleteFunc(specs, func(s types.TestSpec) bool { return s.Text() == text })
		}
	}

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
		conf.RandomizeAllSpecs = true
		runGroup(func() {
			Describe("group", OrderedGroup(), func() {
				BeforeAll(rt.T("BA"))
				AfterAll(rt.T("AA"))
				It("A", rt.T("A"))
				It("B", rt.T("B"))
				It("C", rt.T("C"))
			})
		}, reversed)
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
		}, without("group B"))
		Ω(rt).Should(HaveTracked("BA", "A", "C"))
	})

	It("enforces the timeout supplied to a fresh suite", func() {
		conf.Timeout = 250 * time.Millisecond
		report := runGroup(func() {
			Describe("group", OrderedGroup(), func() {
				It("waits", func(ctx SpecContext) {
					select {
					case <-ctx.Done():
					case <-time.After(5 * time.Second):
					}
				})
			})
		}, all)
		Ω(report.SuiteSucceeded).Should(BeFalse())
		Ω(report.SpecReports[0].State).Should(Equal(types.SpecStateTimedout))
	})
})
