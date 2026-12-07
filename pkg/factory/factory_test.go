// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package factory_test

import (
	"context"

	agentlib "github.com/bborbe/agent"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/agent-pi/pkg/factory"
)

var _ = Describe("CreateAgentProvider", func() {
	var (
		ctx      context.Context
		provider agentlib.AgentProvider
	)

	BeforeEach(func() {
		ctx = context.Background()
		runner := factory.CreatePiRunner("agent", "", "", map[string]string{}, "")
		provider = factory.CreateAgentProvider(runner, map[string]string{})
	})

	It("returns a non-nil provider", func() {
		Expect(provider).NotTo(BeNil())
	})

	It("Get returns the domain agent for TaskTypeLLM", func() {
		agent, err := provider.Get(ctx, agentlib.TaskTypeLLM)
		Expect(err).To(BeNil())
		Expect(agent).NotTo(BeNil())
	})

	It("Get returns the domain agent for TaskTypePi", func() {
		// The pi runtime's own task type; without this entry a `task_type: pi` record
		// routed to pi-headless fails at dispatch with "select agent for task_type".
		agent, err := provider.Get(ctx, agentlib.TaskTypePi)
		Expect(err).To(BeNil())
		Expect(agent).NotTo(BeNil())
	})

	It("Get returns the liveness agent for TaskTypeHealthcheck", func() {
		agent, err := provider.Get(ctx, agentlib.TaskTypeHealthcheck)
		Expect(err).To(BeNil())
		Expect(agent).NotTo(BeNil())
	})

	It("Get returns the SAME liveness agent for TaskTypeOAuthProbe (alias)", func() {
		healthcheckAgent, err := provider.Get(ctx, agentlib.TaskTypeHealthcheck)
		Expect(err).To(BeNil())
		oauthProbeAgent, err := provider.Get(ctx, agentlib.TaskTypeOAuthProbe)
		Expect(err).To(BeNil())
		Expect(oauthProbeAgent).To(BeIdenticalTo(healthcheckAgent))
	})

	Describe("Get with unknown task_type", func() {
		var err error

		BeforeEach(func() {
			_, err = provider.Get(ctx, agentlib.TaskType("bogus"))
		})

		It("returns an error", func() {
			Expect(err).To(HaveOccurred())
		})

		It("error message contains the unknown task_type", func() {
			Expect(err.Error()).To(ContainSubstring("unknown task_type"))
		})

		It("error message contains the offending value quoted", func() {
			Expect(err.Error()).To(ContainSubstring(`"bogus"`))
		})

		It("error message contains the binary name", func() {
			Expect(err.Error()).To(ContainSubstring("agent-pi"))
		})

		It("error message contains the sorted accepted-types list", func() {
			Expect(err.Error()).To(ContainSubstring("[healthcheck llm oauth-probe pi]"))
		})
	})
})

var _ = Describe("CreatePiSessionFactory", func() {
	It("builds a session for a caller with an id and for one without", func() {
		// The two ids are the two shapes this factory serves: a caller with an identity
		// and the task-routed caller with none. The id-to-PersistSession/SessionID
		// derivation is pi.NewSessionFactory's, so what is asserted here is that this
		// wiring reaches it at all — construction only, which is why no runner runs.
		sessions := factory.CreatePiSessionFactory("agent", "", "", map[string]string{})
		Expect(sessions).NotTo(BeNil())
		Expect(sessions.Create("session-a")).NotTo(BeNil())
		Expect(sessions.Create("")).NotTo(BeNil())
	})
})

var _ = Describe("AgentTypeService", func() {
	It("pins the literal the executor stamps, so a rename cannot pass silently", func() {
		// The executor owns this value (AgentTypeService in its CRD types package);
		// agent-pi only reads it. If either side changes the literal the two stop
		// agreeing, and the failure is silent — sessions simply stop persisting,
		// with nothing logged. Pinning it here turns that into a red test.
		Expect(factory.AgentTypeService).To(Equal("service"))
	})
})
