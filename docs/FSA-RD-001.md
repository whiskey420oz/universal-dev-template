# FRESHSTART AEGIS
Product Research and Engineering Foundation
Document ID: FSA-RD-001
Version: 1.0
Date: December 15, 2026
Document Status: Initial Research and Planning Baseline
Project: FreshStart Aegis

## ABSTRACT

FreshStart Aegis is a proposed integrated network defense and Security Operations Center (SOC) platform designed to provide organizations with centralized security monitoring, network threat detection, and automated threat prevention through a dedicated inline security appliance.

The proposed system will operate alongside an organization's existing firewall, positioned between the firewall and the internal network. This architecture will allow Aegis to inspect network traffic passing through the appliance and enforce security policies by allowing legitimate traffic and silently discarding identified malicious traffic.

Rather than independently developing every security component, FreshStart Aegis will integrate established open-source technologies, including Wazuh, OpenSearch, Suricata, Zeek, and MISP. A proprietary orchestration and management layer, referred to as Aegis Core, will coordinate these components into a unified security platform.

The long-term objective is to develop a plug-and-play security appliance that minimizes deployment complexity while providing organizations with network visibility, endpoint monitoring, threat intelligence, security analytics, and automated response capabilities.

The platform is also intended to support future managed SOC operations, allowing an authorized security team to monitor and investigate security events across multiple customer deployments.

## 1. PROJECT OVERVIEW

### 1.1 Background

Organizations increasingly rely on interconnected workstations, servers, applications, and network infrastructure. Traditional perimeter firewalls remain an important component of network security, but a firewall alone does not necessarily provide a unified view of endpoint activity, internal network behavior, security events, and threat intelligence.

FreshStart Aegis is proposed as an additional security layer that integrates these capabilities into one platform.

The project builds upon practical experience using Wazuh and OpenSearch for endpoint monitoring and security event visualization. These technologies provide an initial foundation that can be expanded through network inspection, threat intelligence, and automated prevention.

### 1.2 Project Vision

To develop a plug-and-play network defense and SOC platform that enables organizations to monitor, detect, investigate, and prevent malicious network activity through a unified security appliance.

The intended customer experience is straightforward:

1. Connect the Aegis appliance to the organization's network.
2. Complete initial network and administrative configuration.
3. Allow Aegis to initialize its security components and establish monitoring.
4. Discover available network assets and collect configured endpoint telemetry.
5. Inspect network traffic and identify suspicious activity.
6. Automatically enforce configured prevention policies.
7. Provide security events and investigation capabilities to authorized SOC personnel.

The complexity of integrating individual security technologies should remain behind the Aegis management interface.

### 1.3 Product Positioning

FreshStart Aegis is not intended to replace an organization's existing firewall.

Instead, it is designed to operate alongside existing network security infrastructure, providing additional network inspection, endpoint monitoring, threat intelligence, centralized analytics, and response capabilities.

Its value proposition is the integration of these functions into one coordinated security platform rather than simply offering another firewall or standalone intrusion detection system.

## 2. PRODUCT OBJECTIVES

The primary objectives are:

1. Develop an inline security appliance capable of inspecting network traffic.
2. Detect and silently discard malicious traffic identified by configured prevention policies.
3. Integrate endpoint security monitoring through Wazuh.
4. Provide network visibility and protocol analysis through Zeek.
5. Implement network intrusion detection and prevention through Suricata.
6. Centralize security events and analytics using OpenSearch.
7. Integrate threat intelligence through MISP and suitable external intelligence sources.
8. Provide a unified management and administration interface.
9. Support automated containment and response workflows.
10. Establish an architecture that can eventually support managed SOC operations across multiple organizations.

## 3. DEPLOYMENT ARCHITECTURE

### 3.1 Primary Deployment Model

The initial deployment concept is a physical inline security appliance.

The intended traffic path is:

INTERNET → EXISTING FIREWALL → FRESHSTART AEGIS → INTERNAL NETWORK

The existing firewall remains responsible for its established perimeter security functions, while Aegis provides additional inspection and security capabilities.

All traffic traversing the appliance will be subject to its configured inspection and enforcement policies.

The actual implementation must account for network interfaces, routing, VLANs, addressing, traffic symmetry, and network compatibility.

### 3.2 Inline Inspection

The appliance must support traffic forwarding while simultaneously inspecting packets.

Its responsibilities include:

- Inspecting incoming and outgoing traffic.
- Applying configured detection and prevention rules.
- Identifying suspicious connections and network behavior.
- Discarding traffic that matches applicable prevention policies.
- Forwarding permitted traffic.
- Generating internal security events for investigation.

The physical and logical forwarding architecture remains subject to further engineering research and laboratory testing.

### 3.3 Plug-and-Play Deployment Objective

The product should minimize manual configuration.

The intended system should automate component initialization, service health checks, security rule loading, network discovery, event collection, and dashboard availability wherever technically possible.

The final deployment workflow must account for network topology, VLANs, addressing, routing, existing firewall configurations, and authorized endpoint integrations.

## 4. PRELIMINARY TECHNOLOGY STACK

FreshStart Aegis will prioritize the integration of established open-source technologies.

| Capability | Candidate Technology | Intended Responsibility |
| --- | --- | --- |
| SIEM / SOC | Wazuh | Endpoint monitoring, security events, and alerting |
| Log Analytics | OpenSearch | Event indexing, searching, analytics, and dashboards |
| Network IDS/IPS | Suricata | Network threat detection and inline prevention |
| Network Intelligence | Zeek | Protocol, connection, DNS, and traffic analysis |
| Threat Intelligence | MISP | Indicator management and intelligence correlation |
| Attack Surface Discovery | OWASP Amass | External domain and asset discovery |
| Vulnerability Assessment | Nuclei | Authorized exposure testing using templates |
| Port Discovery | Naabu | Identification of exposed network services |

All technologies remain candidates pending compatibility, performance, security, maintenance, and commercial licensing evaluations.

### 4.1 Integration Principle

The project follows this engineering principle:

Reuse proven technology. Engineer the integration. Own the product experience.

FreshStart Aegis will not attempt to recreate mature security engines without a technical justification.

Its proprietary development effort will focus on:

- Component orchestration.
- Unified configuration.
- Security event normalization and correlation.
- Policy management.
- Automated response.
- Appliance health monitoring.
- Customer-facing management.
- Multi-customer SOC management.

## 5. PROPOSED AEGIS MODULES

| Module | Primary Responsibility |
| --- | --- |
| Aegis Core | Coordinates security services and internal communication |
| Aegis Network Intelligence | Internal network visibility and protocol analysis |
| Aegis Threat Defense | Network inspection, IDS/IPS, and prevention |
| Aegis Threat Intelligence | IP, domain, URL, and indicator reputation |
| Aegis Exposure Intelligence | External attack surface discovery and exposure assessment |
| Aegis Security Operations | SIEM, event correlation, alerting, and investigation |
| Aegis Response | Containment and automated response |
| Aegis Management | Unified administration, configuration, and updates |

Aegis Core will serve as the integration layer between the selected technologies. It is a proprietary development component and will require its own architecture and implementation research.

## 6. CORE SECURITY REQUIREMENTS

### 6.1 Silent Threat Discard

A core product requirement is the ability to silently discard malicious network traffic.

Unlike an explicit rejection, silent dropping does not generate a deliberate TCP reset or ICMP rejection response from Aegis for traffic covered by the relevant policy.

The objective is to avoid unnecessarily disclosing detection and enforcement details to the remote sender.

Requirements:

- Discard packets matching configured prevention rules.
- Do not intentionally generate explicit rejection responses for silent-drop policies.
- Prevent discarded traffic from reaching the protected network.
- Record security events internally.
- Preserve relevant packet or flow metadata where configured.
- Notify authorized SOC personnel.
- Support policy exceptions, review, and rollback.
- Investigate flow-level enforcement for established connections.

Silent dropping does not guarantee that an attacker cannot infer filtering from timeouts or other network behavior.

### 6.2 Internal Security Visibility

Aegis must maintain internal visibility into detected threats and enforcement actions.

The system should distinguish between:

- Detected activity.
- Prevented activity.
- Allowed activity.
- Unresolved suspicious activity.
- Confirmed security incidents.

The absence of an external rejection response must not result in the loss of internal security evidence.

### 6.3 Failure Handling

Because Aegis will operate inline, appliance failure can affect the organization's network connectivity.

Two principal failure behaviors must be investigated.

Fail-open: Traffic bypasses Aegis when its inspection service or appliance fails. Connectivity is prioritized, but security inspection may be temporarily lost.

Fail-closed: Traffic is prevented from passing when Aegis fails. Inspection integrity is prioritized, but network availability may be affected.

The engineering design must investigate:

- Hardware bypass mechanisms.
- Service health monitoring.
- Watchdog and automatic recovery.
- Power-loss behavior.
- Network link failure.
- Inspection process crashes.
- High availability and failover.
- Recovery and event reporting.

The final failure policy must be configurable and appropriate to the customer's operational requirements.

## 7. ENGINEERING STANDARDS AND REFERENCES

FreshStart Aegis will use established engineering standards and cybersecurity frameworks to guide system design, development, testing, and operational security.

These references provide guidance and verification methodologies. Their use does not automatically establish certification or compliance.

### 7.1 Primary Engineering References

NIST SP 800-160 Vol. 1 Rev. 1 — Systems Security Engineering
Primary reference for integrating security throughout the system engineering lifecycle.

NIST Cybersecurity Framework 2.0
Provides an organizational cybersecurity risk-management structure through Govern, Identify, Protect, Detect, Respond, and Recover.

NIST SP 800-115 — Technical Guide to Information Security Testing and Assessment
Provides guidance for planning and conducting technical security assessments.

### 7.2 Network Engineering and Performance References

- IEEE 802.1Q — VLAN tagging and bridging.
- RFC 2544 — Benchmarking network interconnect devices.
- RFC 2889 — Benchmarking methodology for LAN switching devices.
- RFC 9411 — Benchmarking methodology for network security devices.
- RFC 826 — Address Resolution Protocol.

### 7.3 Software and Application Security References

- OWASP Software Assurance Maturity Model (SAMM).
- OWASP Application Security Verification Standard (ASVS).
- CIS Benchmarks for secure system configuration.
- Secure software development and dependency management practices.

### 7.4 Security Operations and Organizational References

- ISO/IEC 27001:2022 — Information Security Management Systems.
- ISO/IEC 27002:2022 — Information Security Controls.
- NIST SP 800-61 Rev. 3 — Incident Response Recommendations and Considerations.
- NIST SP 800-53 Rev. 5 — Security and Privacy Controls.

### 7.5 Software Licensing References

- SPDX license identifiers and documentation.
- Software Bill of Materials (SBOM) practices.
- Individual open-source project licenses and commercial-use terms.

## 8. ENGINEERING CHALLENGES AND VERIFICATION APPROACH

The following challenges are recognized as essential research and engineering requirements.

| No. | Engineering Challenge | Required Investigation and Verification |
| --- | --- | --- |
| 1 | Inline architecture | Compare Layer 2 bridging and Layer 3 routing through architecture research and laboratory testing. |
| 2 | Packet forwarding and inspection | Evaluate Suricata inline modes, forwarding mechanisms, latency, and packet loss. |
| 3 | Hardware requirements | Benchmark throughput, packets per second, concurrent connections, CPU, memory, and storage. |
| 4 | Failure handling | Test power loss, service crashes, hardware bypass, fail-open, fail-closed, and recovery. |
| 5 | Endpoint management | Develop automated Wazuh enrollment, deployment, authentication, and agent lifecycle management. |
| 6 | Event correlation | Establish common event formats, timestamps, asset identities, and correlation logic. |
| 7 | Encrypted traffic | Evaluate available metadata, endpoint telemetry, and authorized selective inspection. |
| 8 | Threat intelligence | Evaluate indicator sources, update frequency, reliability, licensing, and commercial-use terms. |
| 9 | Software licensing | Maintain an SBOM and review component, dependency, and redistribution obligations. |
| 10 | Multi-customer isolation | Design tenant-specific identities, access controls, data boundaries, and security testing. |
| 11 | Installation automation | Develop repeatable appliance provisioning, first-boot configuration, and deployment validation. |
| 12 | Detection accuracy | Establish controlled testing, false-positive measurements, regression tests, and prevention validation. |

Each challenge must result in a documented engineering decision and an appropriate verification report.

## 9. ENGINEERING PRACTICES

The following practices will be applied throughout the project.

### 9.1 Requirements Traceability

Every product requirement must be connected to an architectural decision, an implementation task, and a verification procedure.

### 9.2 Threat Modeling

Identify potential threats against Aegis, its management services, the network it protects, and its customer environments.

STRIDE may be used as an initial threat-modeling methodology.

### 9.3 Failure Mode and Effects Analysis

Use FMEA to identify possible component failures, their consequences, and the measures needed to prevent or mitigate them.

### 9.4 Secure Development Lifecycle

Security must be considered throughout development, including authentication, authorization, dependency management, secret handling, software updates, and code review.

### 9.5 Continuous Integration and Testing

Automated tests should run whenever application code, configurations, integrations, or security rules change.

### 9.6 Evidence-Based Engineering

No feature should be considered validated solely because its documentation claims that it works.

Verification must include reproducible test procedures, recorded results, and documented limitations.

## 10. ENGINEERING DECISION AND COMPLETION CRITERIA

Each significant engineering decision must have an Architecture Decision Record (ADR).

An ADR should contain:

1. Decision ID.
2. Problem being solved.
3. Available alternatives.
4. Selected approach.
5. Technical justification.
6. Applicable standards.
7. Risks and limitations.
8. Verification procedure.
9. Test results.
10. Approval status.

A component or feature cannot be marked complete until:

- Its requirements are documented.
- Its architecture is documented.
- Its dependencies and licenses are reviewed.
- Its security risks are assessed.
- Its implementation has been tested.
- Its performance has been measured where applicable.
- Its failure behavior has been tested where applicable.
- Evidence and test results are recorded.
- Remaining limitations are documented.

## 11. FUTURE MANAGED SOC OPERATIONS

FreshStart Aegis is intended to support a future managed SOC service.

An authorized security operations team will be able to monitor customer deployments, investigate alerts, review incidents, and coordinate response actions.

The platform should eventually support:

- Multiple customer environments.
- Centralized security monitoring.
- Role-based access control.
- Incident investigation.
- Remote policy management.
- Auditable response actions.
- Customer-specific security reporting.

Multi-customer architecture and SOC operating procedures will be investigated in later research chapters.

## 12. RESEARCH ROADMAP

Research and engineering activities will proceed sequentially.

Research Line 01 — Product Requirements and Scope
Status: Initial planning baseline established.
Defines the product vision, intended deployment, capabilities, candidate technologies, security requirements, and engineering scope.

Research Line 02 — Inline Network Architecture and Packet Processing
Primary objective: Determine how FreshStart Aegis can physically and logically forward network traffic while inspecting and silently discarding malicious packets.
Topics:

- Layer 2 transparent bridging.
- Layer 3 routed forwarding.
- Linux networking.
- Suricata inline architecture.
- AF_PACKET.
- NFQUEUE.
- DPDK.
- Firewall integration.
- Packet forwarding and enforcement.

Expected deliverable: Network architecture decision and packet-processing design.

Research Line 03 — Appliance Hardware and Reliability
Topics:

- Hardware selection.
- Network interfaces.
- CPU and memory requirements.
- Throughput benchmarking.
- Fail-open and fail-closed.
- Hardware bypass.
- Watchdog and recovery.
- High availability.

Expected deliverable: Hardware specification and reliability test plan.

Research Line 04 — Security Intelligence Architecture
Topics:

- Wazuh deployment.
- Endpoint enrollment.
- Zeek integration.
- OpenSearch architecture.
- Event normalization.
- Event correlation.
- MISP integration.
- Threat intelligence sources.

Expected deliverable: Security intelligence architecture and integration plan.

Research Line 05 — Product Security and Compliance
Topics:

- Secure development lifecycle.
- Threat modeling.
- Authentication and authorization.
- Encrypted traffic.
- Multi-tenant isolation.
- Open-source licensing.
- SBOM.
- Secure software updates.

Expected deliverable: Product security architecture and compliance register.

Research Line 06 — Installation and Automated Deployment
Topics:

- Appliance provisioning.
- Initial configuration.
- Service orchestration.
- Network discovery.
- Endpoint deployment.
- Policy initialization.
- Health checks.

Expected deliverable: Plug-and-play installation workflow.

Research Line 07 — Laboratory Validation and Performance Testing
Topics:

- Traffic generation.
- Detection accuracy.
- False positives and false negatives.
- Packet loss.
- Throughput and latency.
- Failure injection.
- Recovery.
- Regression testing.

Expected deliverable: Laboratory test report and initial product acceptance criteria.

Research Line 08 — SOC Operations and Multi-Customer Management
Topics:

- Centralized monitoring.
- Tenant isolation.
- Analyst access.
- Incident workflows.
- Response authorization.
- Customer reporting.
- SOC operating procedures.

Expected deliverable: Managed SOC architecture and operational plan.

## 13. CONCLUSION

FreshStart Aegis is envisioned as an integrated network defense and SOC platform built around a dedicated inline security appliance.
Its architecture will combine established open-source security technologies with proprietary orchestration, management, and response capabilities.
The central product requirements are plug-and-play deployment, network traffic inspection, silent threat discard, internal security visibility, reliable failure handling, and future managed SOC support.
The project will follow recognized engineering standards, structured research practices, and evidence-based verification.
Development will proceed incrementally. Each major component must have a documented design, implementation plan, security assessment, and verification procedure before being considered complete.
The next stage of research will establish the detailed network architecture and determine how the proposed technologies can operate together as a reliable inline security appliance.

END OF DOCUMENT
Document ID: FSA-RD-001
Version: 1.0
Status: Initial Research and Planning Baseline
Next Research Line: FSA-RL02 — Inline Network Architecture and Packet Processing Engineering
