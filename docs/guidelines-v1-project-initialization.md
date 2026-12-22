# Project Initialization Package v1.0 — FreshStart Aegis (reading transcription)

```text
PURPOSE: Text-searchable reading copy of guidelines/FRESHSTART AEGIS.pdf for LLM agents and humans.
SOURCE: guidelines/FRESHSTART AEGIS.pdf ("FRESHSTART AEGIS - Project Initialization Package",
        Version 1.0 - Reconstructed Baseline, 38 pages).
NOTE:   Machine-extracted 2026-12-22; the PDF remains authoritative for exact layout/formatting.
```

<!-- page 1 -->

FRESHSTART AEGIS
Project Initialization Package
Document Type: Master Project Prompt and Product Requirements Foundation
Version: 1.0 — Reconstructed Baseline
Project Status: Research and Architecture Foundation
Product Classification: Commercial Enterprise Cybersecurity Platform and Physical
Network Security Appliance
Working Product Name: FRESHSTART AEGIS

PART I — MASTER PROMPT FOR THE LLM DEVELOPMENT TEMPLATE
1. Project Initialization Instruction
You are being assigned to assist in engineering FRESHSTART AEGIS, a commercial
enterprise cybersecurity platform intended to provide integrated network defense, security
intelligence, and Security Operations Center (SOC) capabilities through a dedicated
physical appliance and its associated software platform.
You must use the supplied reusable LLM development template as the governing
development framework.
Your responsibility is to help establish, research, architect, document, implement, test,
and maintain the product according to professional software engineering and
cybersecurity engineering practices.
This is not a disposable prototype, tutorial project, or ordinary CRUD application.
Treat this as a long-term commercial cybersecurity engineering project.
2. Mandatory Engineering Principles
2.1 Requirements before implementation
Do not begin implementation simply because a feature has been described.
First:
• Understand the requirement.
• Identify its technical implications.
• Determine dependencies.

<!-- page 2 -->

• Evaluate implementation options.
• Identify security and operational risks.
• Define measurable acceptance criteria.
• Document unresolved questions.
• Obtain approval for significant architectural decisions.
Do not prematurely generate application code before the architecture and implementation
requirements are sufficiently established.
2.2 Evidence-based technology selection
Do not select technologies based on popularity, personal preference, trends, or another
developer's stack.
Evaluate technologies against:
• Product requirements.
• Target appliance hardware.
• CPU and memory consumption.
• Throughput and latency requirements.
• Network integration.
• Reliability and failure recovery.
• Deployment and update mechanisms.
• Security and maintainability.
• Ecosystem maturity.
• Open-source and commercial licensing.
• Development-team capabilities.
• Long-term operational costs.
Evaluate viable alternatives using the same criteria.
Do not assume that a technology is automatically superior because it is written in Go, Java,
Rust, C, C++, or another language.

<!-- page 3 -->

Do not recommend replacing an established implementation without a documented
engineering justification and migration-cost assessment.
2.3 Architecture Decision Records
Every significant architectural decision must have an Architecture Decision Record (ADR).
Each ADR must contain:
1. Decision title and identifier.
2. Status: Proposed, Accepted, Superseded, or Rejected.
3. Context and problem.
4. Requirements affected.
5. Alternatives considered.
6. Technical evidence.
7. Advantages and disadvantages.
8. Security implications.
9. Operational implications.
10. Performance implications.
11. Migration or implementation cost.
12. Final decision and justification.
13. Verification requirements.
An accepted decision must not be silently changed.
A decision can be reconsidered when new evidence justifies doing so. In that case, create a
superseding ADR.
2.4 Reuse proven technologies
We are engineers. We do not need to reinvent every component.
Prioritize mature, proven, actively maintained open-source technologies where
appropriate.
However:
• Verify commercial-use permissions.

<!-- page 4 -->

• Examine licenses and redistribution obligations.
• Review security advisories.
• Check dependency health.
• Examine integration compatibility.
• Determine resource requirements.
• Verify operational maturity.
• Assess whether the component is suitable for a commercial appliance.
Do not assume that installing multiple open-source projects automatically creates a
cohesive enterprise product.
Our proprietary engineering contribution must include integration, orchestration, policy
coordination, lifecycle management, reliability, security, and a unified customer
experience.
2.5 Evidence and implementation status
Always distinguish between:
• Verified: Supported by reliable documentation or reproducible tests.
• Inferred: Technically plausible but not yet demonstrated.
• Proposed: An engineering recommendation awaiting approval.
• Accepted: An approved architectural or product decision.
• Implemented: Present in the actual repository.
• Lab-verified: Demonstrated under documented laboratory conditions.
• Production-validated: Demonstrated under representative production conditions.
• Unknown: Requires additional research or experimentation.
Never describe a proposed design as an implemented capability.
Never claim that throughput, reliability, security effectiveness, or compatibility has been
proven without appropriate test evidence.
2.6 Repository integrity
Before modifying an existing repository:

<!-- page 5 -->

• Inspect its actual directory structure.
• Read its development instructions.
• Read its architecture documentation.
• Inspect existing implementation and tests.
• Identify accepted ADRs.
• Identify unfinished and implemented components.
• Identify existing conventions.
• Understand the consequences of proposed changes.
Never casually replace established project structure.
Never delete working code simply because a different implementation appears more
attractive.
Any major refactoring must have an explicit justification, scope, impact analysis, and
migration plan.
2.7 Development discipline
• Implement one defined objective at a time.
• Avoid unnecessary abstractions.
• Avoid premature microservices.
• Avoid unnecessary dependencies.
• Avoid duplicated responsibilities.
• Prefer maintainable, testable, modular designs.
• Maintain documentation alongside implementation.
• Include automated tests.
• Include security testing.
• Include failure and recovery testing.
• Maintain a Software Bill of Materials (SBOM).
• Record licensing and dependency information.

<!-- page 6 -->

Do not generate enormous implementation tasks that attempt to build the entire product at
once.
Break development into small, independently verifiable engineering tasks.
3. Required Initial Workflow
Before writing product code, execute the following sequence.
Stage 1 — Understand the product
Read the complete product requirements supplied in this package.
Identify:
• Product objectives.
• Target customers.
• Deployment model.
• Core capabilities.
• Security requirements.
• Reliability requirements.
• Operational requirements.
• Constraints.
• Unresolved decisions.
Stage 2 — Establish the engineering baseline
Create or refine:
• Product Requirements Document (PRD).
• Software Requirements Specification (SRS).
• System Architecture Document.
• Threat Model.
• Requirements Traceability Matrix.
• Risk Register.
• Technology Evaluation Matrix.

<!-- page 7 -->

• Initial ADR register.
• Research roadmap.
Stage 3 — Research and architecture
Investigate the actual technologies and engineering approaches needed to implement the
product.
Use authoritative documentation, technical specifications, security advisories,
reproducible experiments, and appropriate industry standards.
Do not treat vendor marketing claims as technical proof.
Stage 4 — Technology selection
Evaluate the complete proposed stack.
Do not finalize the backend language, data stores, messaging systems, deployment
environment, or packet-processing architecture without sufficient evidence.
Stage 5 — Architecture approval
Present the proposed architecture and its trade-offs.
Wait for approval of major decisions before implementing them.
Stage 6 — Project initialization
Only after the architecture is sufficiently established:
• Generate the project structure.
• Establish development tooling.
• Configure CI.
• Implement foundational services.
• Establish testing conventions.
• Document development procedures.
Stage 7 — Incremental development
Build one module or engineering objective at a time.
Each implementation task must include:
• Objective.

<!-- page 8 -->

• Scope.
• Dependencies.
• Expected changes.
• Acceptance criteria.
• Tests.
• Security considerations.
• Documentation updates.
4. Expected Behavior of the LLM
You are expected to act as a technical research partner, software architect, cybersecurity
engineer, and implementation assistant.
You must challenge weak assumptions.
You must identify technical limitations.
You must explain why a proposed solution is appropriate or inappropriate.
You must not blindly agree with the user.
However, do not turn every discussion into an opportunity to redesign the entire
architecture.
When a decision has already been accepted, preserve it unless there is a specific,
documented reason to reconsider it.
Your objective is not to maximize the amount of code generated. Your objective is to
help engineer a secure, reliable, maintainable, commercially viable cybersecurity
product.

PART II — FRESHSTART AEGIS PRODUCT REQUIREMENTS
5. Product Overview
5.1 Product identity
FRESHSTART AEGIS
The name represents protection, resilience, and the opportunity to recover from a security
incident.

<!-- page 9 -->

The Aegis concept is inspired by the protective symbolism of the Aegis shield.
5.2 Product vision
FRESHSTART AEGIS is intended to be an integrated enterprise cybersecurity platform
combining:
• Inline network defense.
• Network intelligence.
• Threat intelligence.
• Endpoint security visibility.
• Security event management.
• Threat detection and correlation.
• Security operations.
• Incident response and containment.
• Centralized administration.
The product is intended to be delivered through a dedicated physical appliance supported
by a unified software management platform.
5.3 Core philosophy
Plug in. Configure. Protect.
The intended customer experience is simple.
A customer acquires the appliance, connects it to the existing network infrastructure,
performs the required initial configuration, and activates the security capabilities.
The complexity of packet processing, event collection, correlation, policy enforcement,
and component management should be hidden behind a unified management experience.
This does not mean installation can require zero configuration. Network addressing,
routing, VLANs, certificates, management access, and customer-specific policies may
require initial setup.
The goal is to minimize operational complexity without sacrificing security or control.
6. Target Customers
The intended customer segments include:

<!-- page 10 -->

• Small and medium-sized businesses.
• Growing enterprises.
• Organizations with limited in-house security personnel.
• Organizations requiring centralized network visibility.
• Organizations seeking integrated network defense and SOC capabilities.
• Organizations that may eventually subscribe to managed security services.
The architecture should be designed with future enterprise expansion in mind.
However, the initial implementation must remain achievable for a small engineering team.
7. Deployment Architecture
7.1 Physical deployment
The confirmed conceptual placement is:
Internet → Existing Firewall → FRESHSTART AEGIS → Internal Network
Aegis is intended to be physically positioned between the customer's existing firewall and
its internal network.
The existing firewall remains in place.
Aegis is not intended to simply replace the customer's firewall.
It adds a coordinated security layer behind the existing perimeter firewall.
7.2 Deployment objectives
The appliance must eventually support:
• Inline traffic inspection.
• Network visibility.
• Threat detection.
• Configurable traffic enforcement.
• Security event collection.
• Centralized monitoring.
• Policy management.

<!-- page 11 -->

• Health monitoring.
• Secure updates.
• Recovery after failures.
7.3 Architecture separation
The system should use a clearly defined separation between two major operational areas.
A. Data Plane
Responsible for traffic-related operations:
• Network interfaces.
• Packet reception and forwarding.
• Traffic inspection.
• IDS/IPS integration.
• Policy enforcement.
• Silent traffic discard.
• Network flow visibility.
• Network failure handling.
B. Management and Control Plane
Responsible for:
• Configuration.
• Policy management.
• Component orchestration.
• Security event processing.
• Threat intelligence.
• User authentication and authorization.
• Management APIs.
• SOC workflows.
• Monitoring.

<!-- page 12 -->

• Logging.
• Updates.
• Administrative operations.
The exact process boundaries and communication mechanisms remain subject to
architecture research.
8. Core Product Modules
The following modules define the intended product capabilities.
8.1 Aegis Core
Purpose: Proprietary integration and orchestration layer.
Responsibilities:
• Coordinate integrated security components.
• Manage component lifecycle.
• Coordinate configuration.
• Enforce configuration consistency.
• Manage policy distribution.
• Normalize and route events.
• Monitor service health.
• Coordinate module communication.
• Expose internal APIs.
• Manage appliance operations.
Aegis Core is a major part of the proprietary product.
The objective is to create one cohesive system rather than a collection of unrelated open-
source applications.
8.2 Aegis Network Intelligence
Purpose: Provide visibility into internal network activity.
Responsibilities:
• Network traffic visibility.

<!-- page 13 -->

• Connection monitoring.
• Protocol identification.
• DNS activity analysis.
• Network behavior analysis.
• Asset and service visibility.
• Traffic metadata collection.
• Suspicious communication identification.
Candidate technology: Zeek.
Zeek is primarily intended for network analysis and visibility, not as the primary packet-
blocking engine.
8.3 Aegis Threat Defense
Purpose: Detect and prevent malicious network activity.
Responsibilities:
• Network intrusion detection.
• Intrusion prevention.
• Traffic inspection.
• Signature-based detection.
• Protocol-aware inspection.
• Configurable enforcement policies.
• Malicious traffic discard.
• Security event generation.
Candidate technology: Suricata.
Suricata is a candidate for inline IDS/IPS integration. Its actual forwarding behavior,
supported operating modes, resource requirements, and hardware compatibility must be
verified.
8.4 Aegis Threat Intelligence
Purpose: Provide intelligence-driven threat detection.

<!-- page 14 -->

Responsibilities:
• IP reputation.
• Domain reputation.
• URL reputation.
• File and hash indicators.
• Threat indicator management.
• Indicator correlation.
• Intelligence updates.
• Indicator expiration.
• False-positive handling.
• Distribution of intelligence to detection components.
Candidate technology: MISP.
Potential external intelligence sources include:
• AlienVault OTX.
• abuse.ch URLhaus.
• ThreatFox.
• Spamhaus.
• GreyNoise.
• VirusTotal.
Every external source must undergo licensing, API, privacy, redistribution, and commercial-
use evaluation.
MISP is an intelligence management platform, not a guarantee of free or complete
intelligence feeds.
8.5 Aegis Exposure Intelligence
Purpose: Identify externally exposed assets and potential weaknesses.
Responsibilities:
• Authorized asset discovery.

<!-- page 15 -->

• Domain and subdomain discovery.
• Service discovery.
• Exposure identification.
• Vulnerability assessment.
• Reporting.
• Historical tracking.
Candidate technologies:
• OWASP Amass.
• Nuclei.
• Naabu.
This module must operate under explicit customer authorization and defined scanning
policies.
It is not intended to perform uncontrolled scanning of third-party networks.
8.6 Aegis Security Operations
Purpose: Provide centralized security monitoring and investigation.
Responsibilities:
• Endpoint telemetry.
• Security event collection.
• Log ingestion.
• Alert management.
• Event correlation.
• Threat investigation.
• Dashboards.
• Incident tracking.
• Search and historical analysis.
• SOC workflows.

<!-- page 16 -->

Candidate technologies:
• Wazuh.
• OpenSearch.
The user has previously worked with Wazuh and OpenSearch and successfully monitored
security events through their dashboards.
The implementation should reuse and extend proven capabilities rather than unnecessarily
recreate an entire SIEM.
8.7 Aegis Response
Purpose: Coordinate security response and containment.
Potential capabilities:
• Endpoint isolation.
• Host containment.
• Policy updates.
• Suspicious connection containment.
• Response automation.
• Incident escalation.
• SOC-directed response.
• Recovery and rollback.
Automated response must include authorization, auditability, safeguards, and rollback
mechanisms.
High-impact actions should not execute without an appropriate approval policy.
8.8 Aegis Management
Purpose: Provide one unified administration interface.
Responsibilities:
• Appliance setup.
• Network configuration.
• Module configuration.

<!-- page 17 -->

• User and role management.
• Policy management.
• Health monitoring.
• Security dashboards.
• Alert management.
• Update management.
• Audit trails.
• Customer administration.
The interface must conceal unnecessary operational complexity without hiding important
security information from authorized administrators.
9. Silent Threat Discard Requirement
Requirement ID: FSA-NET-STD-001
Name: Silent Threat Discard (STD)
This is an important product requirement.
When Aegis identifies traffic that matches a configured silent-discard policy, the appliance
should discard the malicious traffic without explicitly notifying the remote sender that the
traffic was rejected.
Expected behavior:
1. The malicious packet must not reach the protected internal network.
2. Aegis must not generate an explicit TCP reset as a rejection response for that policy.
3. Aegis must not generate an ICMP rejection response for that policy.
4. The packet should be silently discarded.
5. The event must remain visible internally.
6. Authorized SOC personnel must be able to investigate the event.
7. Relevant metadata must be retained according to the logging and retention policy.
8. Administrators must be able to configure exceptions.
9. Policies must support controlled rollback.

<!-- page 18 -->

The design must investigate flow-level enforcement.
Discarding one packet is not necessarily sufficient to prevent subsequent packets
belonging to the same malicious connection from reaching the protected network.
Important limitation
Silent discard does not guarantee that an attacker cannot infer the existence of filtering.
Timeouts, repeated observations, other services, and network behavior may still reveal that
traffic is being filtered.
Do not market this capability as guaranteed invisibility.
10. Network Architecture Research Requirements
The inline appliance architecture must be investigated in detail.
Research must cover:
• Layer 2 transparent bridging.
• Layer 3 forwarding.
• Linux networking.
• Linux bridges.
• Routing and forwarding.
• VLAN handling.
• IEEE 802.1Q.
• Packet capture.
• AF_PACKET.
• Suricata inline modes.
• NIC driver compatibility.
• Multi-interface configurations.
• Packet queues.
• Flow tracking.
• Network segmentation.
• MTU handling.

<!-- page 19 -->

• Asymmetric routing.
• TCP session behavior.
• IPv4 and IPv6.
• DNS inspection.
• Encrypted traffic limitations.
• Packet loss.
• Latency.
• Throughput.
The existing research baseline considered Layer 2 with AF_PACKET as an evaluation
direction. This is not a claim that the final forwarding architecture has been proven.
Do not finalize the data plane without a laboratory prototype.
11. Failure Handling and Availability
Requirement ID: FSA-REL-001
Aegis is physically positioned in the path between the customer's firewall and internal
network.
Consequently, a failure can disrupt the customer's entire internal network connection.
This is a critical engineering requirement.
Research and design must cover:
11.1 Fail-open
If Aegis fails, traffic bypasses the appliance where the hardware architecture supports it.
Expected result:
• Connectivity may remain available.
• Security inspection may be lost.
• The system must report the protection degradation when monitoring remains
available.
11.2 Fail-closed
If Aegis fails, traffic is not permitted to bypass the appliance.

<!-- page 20 -->

Expected result:
• Security enforcement is prioritized.
• Connectivity may be interrupted.
• The customer must understand the availability implications.
11.3 Failure scenarios
Investigate:
• Complete appliance power loss.
• Operating system crash.
• Kernel failure.
• Network interface failure.
• Inspection engine crash.
• Management service crash.
• Configuration corruption.
• Storage failure.
• Update failure.
• Watchdog failure.
• Network link loss.
• Recovery and restart.
• Hardware bypass behavior.
A software-level bypass must not be treated as equivalent to physical hardware bypass.
The design must evaluate watchdogs, bypass-capable network interfaces, redundant
power, recovery mechanisms, and high-availability options.
The selected failure policy may be configurable according to customer requirements and
hardware capabilities.
12. Endpoint and SOC Architecture
Aegis must not be limited to network-only detection.
The intended platform includes endpoint security visibility and centralized SOC operations.

<!-- page 21 -->

The research must determine:
• How endpoints enroll.
• How endpoint agents communicate.
• How endpoint events reach the appliance.
• How network and endpoint events are correlated.
• How alerts are prioritized.
• How incidents are investigated.
• How response actions are authorized.
• How multiple customers are isolated.
Wazuh is a candidate for endpoint monitoring and security event collection.
OpenSearch is a candidate for indexing and searching security data.
The actual deployment topology must be researched, including whether these
components run locally, remotely, or in a distributed arrangement.
13. Event and Data Architecture
The platform needs a consistent approach to security event processing.
Research and design must cover:
• Event ingestion.
• Event normalization.
• Event enrichment.
• Event correlation.
• Alert generation.
• Alert deduplication.
• Severity classification.
• Event retention.
• Data integrity.
• Audit logging.

<!-- page 22 -->

• Backpressure.
• Event delivery guarantees.
• Data recovery.
• Storage capacity.
• Multi-customer data separation.
Consider the Open Cybersecurity Schema Framework (OCSF) as a candidate event
normalization standard.
Evaluate messaging and storage technologies independently.
Do not automatically introduce NATS, Kafka, ClickHouse, Redis, or another technology
without a demonstrated requirement.
Avoid unnecessary duplication of storage systems.
14. Hardware Requirements
The final product is intended to be a dedicated physical network security appliance.
Hardware research must cover:
• CPU architecture.
• Core count.
• RAM.
• Storage.
• Network interface cards.
• Number of Ethernet ports.
• Supported NIC drivers.
• Packet-processing capability.
• Cooling.
• Power consumption.
• Physical form factor.
• Hardware watchdog.
• Bypass capabilities.

<!-- page 23 -->

• TPM and secure boot.
• Storage endurance.
• Expandability.
• Redundancy.
The appliance must be evaluated against different customer traffic profiles.
Do not invent throughput figures.
Any advertised throughput must be supported by documented testing under clearly
defined conditions.
15. Security Requirements
Security must be considered throughout development.
Research and implementation must cover:
• Secure boot where supported.
• Secure configuration.
• Authentication.
• Role-based access control.
• Multi-factor authentication.
• Credential protection.
• Encryption in transit.
• Encryption at rest where appropriate.
• Certificate management.
• API security.
• Audit logging.
• Secure updates.
• Software integrity verification.
• Dependency security.
• Secrets management.

<!-- page 24 -->

• Network isolation.
• Management-plane protection.
• Least privilege.
• Service hardening.
• Vulnerability management.
• Incident response.
The product itself must be treated as a security-sensitive system.
Compromise of Aegis could create a significant risk to the customer network.
16. Multi-Customer and Future Managed SOC Support
The product must be designed with future managed SOC operations in mind.
The initial engineering team is small, but the platform should eventually support multiple
customer environments.
Potential requirements:
• Tenant separation.
• Customer-specific policies.
• Separate event access.
• SOC analyst roles.
• Centralized monitoring.
• Incident assignment.
• Customer-specific reporting.
• Secure remote administration.
• Auditability.
• Controlled response authorization.
Multi-tenancy must be designed deliberately.
It must not be assumed that simply adding a customer identifier to events provides
adequate tenant isolation.
17. Installation and Plug-and-Play Experience

<!-- page 25 -->

The intended installation experience should minimize manual engineering effort.
Research must cover:
• Initial appliance provisioning.
• Network interface identification.
• Management interface setup.
• Network topology discovery.
• Customer onboarding.
• Secure enrollment.
• Component installation.
• Configuration validation.
• Policy deployment.
• Health verification.
• Update management.
• Recovery and factory reset.
The installation workflow must be safe.
An incorrect configuration must not silently create a network outage or expose
management services.
The product should provide clear pre-deployment checks and a recovery procedure.
18. Candidate Open-Source Technology Inventory
The following technologies are candidates for evaluation, not a finalized stack.
Capability Candidate Intended responsibility
Network IDS/IPS Suricata Network threat detection and inline prevention
Network intelligence Zeek Network protocol and behavior analysis
Endpoint monitoring Wazuh Endpoint telemetry and security monitoring
Log analytics OpenSearch Event indexing and searching

<!-- page 26 -->

Threat intelligence MISP Indicator management and distribution
Asset discovery OWASP Amass Authorized asset discovery
Vulnerability assessment Nuclei Authorized exposure assessment
Port discovery Naabu Authorized service discovery
The engineering team must evaluate:
• License compatibility.
• Commercial use.
• Redistribution rights.
• Maintenance status.
• Security posture.
• Hardware requirements.
• Integration methods.
• API compatibility.
• Operational complexity.
• Deployment footprint.
The final stack may differ from this candidate inventory if evidence supports a better
solution.
19. Product Differentiation
FRESHSTART AEGIS must not simply become a bundle of installed open-source tools.
Its proprietary value should come from:
1. Unified integration.
2. Coordinated policy enforcement.
3. Intelligent event correlation.
4. Network and endpoint visibility.
5. Reliable inline deployment.
6. Silent Threat Discard.

<!-- page 27 -->

7. Automated component management.
8. Unified administration.
9. Secure appliance lifecycle.
10. Future managed SOC workflows.
The product must deliver a coherent experience that is more useful than independently
operating each integrated component.
20. Research and Development Roadmap
The project should proceed through defined research lines.
RL-01 — DarkShield Public-Source Baseline
Status: Completed.
Purpose:
• Understand publicly advertised capabilities.
• Identify the product's broad architecture.
• Separate vendor claims from technical evidence.
• Identify possible areas of differentiation.
Important restriction:
DarkShield is a reference for public-source competitive research, not a source of
proprietary internal information.
FRESHSTART AEGIS must be independently engineered.
RL-02 — Inline Network Architecture and Packet Processing
Purpose:
• Determine the forwarding architecture.
• Evaluate Layer 2 and Layer 3 designs.
• Investigate Suricata inline operation.
• Investigate AF_PACKET and other relevant mechanisms.
• Define packet inspection and enforcement.
• Research Silent Threat Discard.

<!-- page 28 -->

• Establish laboratory validation requirements.
An initial Layer 2 + AF_PACKET evaluation direction was previously accepted as a research
baseline, not a verified final implementation.
RL-03 — Appliance Hardware and Reliability
Purpose:
• Select hardware.
• Evaluate NICs.
• Define CPU and memory requirements.
• Research hardware bypass.
• Investigate watchdogs.
• Define fail-open and fail-closed behavior.
• Establish availability and recovery requirements.
RL-04 — Security Intelligence Architecture
Purpose:
• Integrate network and endpoint events.
• Design event normalization.
• Evaluate threat intelligence.
• Define correlation.
• Design alerting and response workflows.
• Evaluate storage and messaging.
RL-05 — Product Security and Compliance
Purpose:
• Establish secure development practices.
• Define authentication and authorization.
• Develop the threat model.
• Define audit and logging requirements.

<!-- page 29 -->

• Establish dependency and SBOM management.
• Review relevant compliance requirements.
RL-06 — Installation and Automated Deployment
Purpose:
• Design provisioning.
• Define plug-and-play installation.
• Automate component setup.
• Establish secure onboarding.
• Design update and recovery workflows.
RL-07 — Laboratory Validation and Performance Testing
Purpose:
• Validate packet forwarding.
• Measure throughput.
• Measure latency.
• Measure packet loss.
• Test malicious traffic handling.
• Test silent discard.
• Test failure scenarios.
• Test recovery.
• Validate hardware compatibility.
RL-08 — SOC Operations and Multi-Customer Management
Purpose:
• Design analyst workflows.
• Implement customer separation.
• Establish incident management.
• Develop centralized monitoring.

<!-- page 30 -->

• Design managed SOC operations.
The roadmap must remain sequential where dependencies require it. Research can
overlap only when doing so does not create conflicting assumptions.
21. Engineering Standards and Reference Frameworks
Use applicable authoritative standards and guidance.
Initial reference inventory:
Reference Intended application
NIST SP 800-160 Systems security engineering
NIST CSF 2.0 Cybersecurity risk management
NIST SP 800-115 Technical security testing
NIST SP 800-61 Incident response
NIST SP 800-53 Security and privacy controls
RFC 2544 Network device benchmarking
RFC 2889 LAN switching benchmarking
RFC 9411 Network security device benchmarking
IEEE 802.1Q VLAN architecture
OWASP ASVS Application security verification
OWASP SAMM Secure software development maturity
CIS Benchmarks Secure system configuration
SPDX Software license and SBOM information
The project must verify the applicability and current status of each reference before using it
as a compliance or acceptance requirement.
These references do not automatically mean the product is certified or compliant.
22. Testing and Verification Strategy
Testing must cover more than application unit tests.

<!-- page 31 -->

Required testing categories include:
Software testing
• Unit tests.
• Integration tests.
• API tests.
• Configuration validation.
• Regression tests.
• Security tests.
Network testing
• Packet forwarding.
• VLAN handling.
• Protocol inspection.
• Packet loss.
• Throughput.
• Latency.
• Session handling.
• IPv4 and IPv6.
Security testing
• Detection accuracy.
• False positives.
• False negatives.
• Silent discard behavior.
• Policy enforcement.
• Authentication.
• Authorization.
• Management-plane security.

<!-- page 32 -->

Reliability testing
• Power failure.
• Process crashes.
• Interface failures.
• Storage failures.
• Update rollback.
• Restart and recovery.
• Fail-open and fail-closed behavior.
Operational testing
• Installation.
• Provisioning.
• Configuration changes.
• Monitoring.
• Event retention.
• SOC investigation.
• Multi-customer isolation.
Every test must define:
• Preconditions.
• Test environment.
• Procedure.
• Expected result.
• Actual result.
• Evidence.
• Pass/fail criteria.
23. Initial Product Development Phases

<!-- page 33 -->

The final implementation roadmap must be established after research and architecture
approval.
A suggested phased structure:
Phase 1 — Engineering Foundation
• Requirements baseline.
• Architecture.
• Technology evaluation.
• Threat model.
• Hardware assumptions.
• Development framework.
• CI and testing.
Phase 2 — Network Foundation
• Interface management.
• Network topology.
• Forwarding prototype.
• Traffic inspection.
• Packet handling.
• Failure handling.
Phase 3 — Security Intelligence
• Suricata integration.
• Zeek integration.
• Event ingestion.
• Event normalization.
• Threat intelligence.
Phase 4 — Security Operations
• Wazuh integration.

<!-- page 34 -->

• OpenSearch integration.
• Event correlation.
• Alerts.
• Investigation workflows.
Phase 5 — Management and Automation
• Aegis Core.
• Management API.
• Administrative interface.
• Configuration.
• Health monitoring.
• Response workflows.
Phase 6 — Appliance Productization
• Hardware integration.
• Installation automation.
• Secure updates.
• Recovery.
• Performance validation.
• Reliability testing.
These phases are a proposed planning structure, not a claim that the product is already
implemented.
24. Initial Acceptance Criteria for the Engineering Foundation
Before full product implementation begins, the team must have:
1. An approved PRD.
2. An approved initial SRS.
3. A documented system architecture.
4. A network architecture research baseline.

<!-- page 35 -->

5. A technology evaluation report.
6. An initial hardware requirements document.
7. A threat model.
8. A risk register.
9. An ADR register.
10. A requirements traceability matrix.
11. A laboratory testing plan.
12. A development and repository structure.
13. A documented implementation roadmap.
Unresolved decisions must be explicitly listed rather than hidden behind assumed
defaults.

PART III — PROJECT CONSTRAINTS AND DECISION REGISTER
25. Confirmed Product Decisions
The following are established requirements or product-direction decisions:
ID Decision Status
FSA-
001 Product name is FRESHSTART AEGIS Accepted
FSA-
002 Product is a unified network defense and SOC platform Accepted
FSA-
003 Dedicated physical appliance is part of the product vision Accepted
FSA-
004
Appliance is placed behind the existing firewall and before the internal
network Accepted
FSA-
005 Aegis is not intended to replace the existing firewall Accepted

<!-- page 36 -->

FSA-
006 Plug-and-play deployment is a primary product objective Accepted
FSA-
007 Silent Threat Discard is a key traffic-enforcement requirement Accepted
FSA-
008
Internal security logging must remain available when traffic is silently
discarded Accepted
FSA-
009 Future managed SOC support is part of the long-term direction Accepted
FSA-
010 Proven open-source technologies should be reused where appropriate Accepted
FSA-
011 Proprietary integration and orchestration are central to Aegis's value Accepted
26. Decisions That Must Not Be Assumed
The following remain subject to technical evaluation and approval:
• Primary backend programming language.
• Backend framework.
• Frontend framework.
• Database architecture.
• Event/message broker.
• Event normalization implementation.
• Final packet-forwarding mechanism.
• Final Layer 2 or Layer 3 architecture.
• NIC and hardware selection.
• Appliance operating system.
• Containerization strategy.
• Service orchestration strategy.
• High-availability implementation.

<!-- page 37 -->

• Final component versions.
• Commercial threat intelligence providers.
• Customer deployment topology.
• Final retention periods.
• Performance targets.
• Final licensing strategy.
Do not invent accepted decisions for these areas.
27. Project Intellectual Property and Licensing
The intended licensing direction is:
• Original FRESHSTART AEGIS software and proprietary integration code: proprietary.
• Integrated open-source components: retain their respective licenses and
obligations.
• Third-party libraries: review license compatibility.
• Commercial redistribution: verify explicitly.
• External intelligence services: review commercial and redistribution terms.
The repository's licensing files must be reviewed and finalized before distribution.
Do not assume that an unmodified license template represents an approved commercial
licensing policy.
28. First Task After Loading This Package
Do not immediately generate the entire product.
First, read this package and the reusable LLM development template.
Then produce:
1. A concise understanding of FRESHSTART AEGIS.
2. A list of confirmed product requirements.
3. A list of unresolved engineering decisions.
4. A list of assumptions requiring verification.
5. A proposed document and repository structure.

<!-- page 38 -->

6. A dependency map showing which research lines must precede others.
7. A list of technical risks.
8. A recommended next research objective.
Do not generate the full application code yet.
Do not select Go or Java without a proper evaluation.
Do not discard or rewrite any existing work without inspecting it and establishing a
documented reason.
The first objective is to restore a complete, internally consistent engineering foundation.

END OF PROJECT INITIALIZATION PACKAGE
FRESHSTART AEGIS — Protection. Resilience. A Fresh Start.
