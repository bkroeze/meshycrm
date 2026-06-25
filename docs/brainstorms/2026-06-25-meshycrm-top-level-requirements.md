---
date: 2026-06-25
topic: meshycrm-top-level
title: MeshyCRM Top-Level Product Shape
---

# MeshyCRM Top-Level Product Shape

## Summary

MeshyCRM starts as a local-first relationship source of truth for solo operators who currently keep relationship knowledge in unstructured Markdown. It converts notes into reusable contact, relationship, event, and service context that remains agent-accessible via AXI, while external tools like Google Workspace and Calendar remain imports or projections.

---

## Problem Frame

The current source material is useful but inefficient: relationship knowledge lives in Markdown notes that agents can read, but cannot reliably reuse as structured data. Notes about old teammates, references, future collaboration possibilities, birthdays, important dates, services, and configuration context are valuable because they accumulate over years.

Google Workspace and Google Calendar can provide useful views and import surfaces, but they should not become the personal authority for relationship memory. The product needs to preserve the user's own local source of truth while still making selected facts usable by external tools, agents, and automation.

---

## Key Decisions

- **Solo operators first.** The first product shape serves people who manage personal, professional, sales, and service relationships without a dedicated CRM team.
- **Source of truth over sync hub.** MeshyCRM owns the canonical record, and external systems reflect selected data rather than becoming the authority.
- **Agent-compatible over AI-inside.** The app exposes reliable AXI-friendly structure for agents and automation instead of generating responses itself.
- **Services count as contacts.** A service, local tool, project, vendor, or system can be represented alongside people and organizations when relationship-like context matters.
- **Mesh is a direction, not the first slice.** Permissioned mesh sharing remains part of the product identity, but the local source-of-truth experience must become useful before inter-instance sharing.

---

## Actors

- A1. **Solo operator:** The primary user who owns the local relationship record and decides what gets imported, structured, queried, or projected.
- A2. **Agent or automation:** A tool that queries MeshyCRM through AXI or uses exported context to perform work outside the app.
- A3. **External workspace surface:** A tool such as Google Workspace or Google Calendar that can import from or receive selected projected facts.
- A4. **Future mesh peer:** Another MeshyCRM instance that may eventually receive permissioned, filtered information.

---

## Key Flows

- F1. Markdown relationship capture
  - **Trigger:** The solo operator has existing Markdown notes about people, services, teams, projects, or important dates.
  - **Actors:** A1
  - **Steps:** The user brings notes into MeshyCRM; the app identifies reusable relationship facts; the user can keep, correct, or discard extracted structure.
  - **Outcome:** Previously unstructured notes become queryable local records without losing their original context.
  - **Covered by:** R1, R2, R3

- F2. Agent query
  - **Trigger:** An agent or automation needs relationship context for a task.
  - **Actors:** A2
  - **Steps:** The agent queries MeshyCRM through AXI; MeshyCRM returns structured context the caller is allowed to access.
  - **Outcome:** The agent gets reusable facts without scraping Markdown or asking an LLM to infer structure every time.
  - **Covered by:** R7, R8, R9

- F3. External projection
  - **Trigger:** The user wants selected MeshyCRM facts to appear in a calendar, workspace, or other external surface.
  - **Actors:** A1, A3
  - **Steps:** The user chooses which facts or events should leave MeshyCRM; the app prepares an outbound representation; the external tool receives that selected data as a view.
  - **Outcome:** External tools become useful surfaces while MeshyCRM remains canonical.
  - **Covered by:** R10, R11, R12

- F4. Future mesh sharing
  - **Trigger:** The user wants to share filtered relationship context with another MeshyCRM instance.
  - **Actors:** A1, A4
  - **Steps:** The user defines what another instance may know; MeshyCRM shares only permitted information.
  - **Outcome:** Mesh sharing never requires exposing private source data to peers.
  - **Covered by:** R13, R14, R15

```mermaid
flowchart TB
  M[Markdown notes] --> S[MeshyCRM local source of truth]
  W[Workspace data] --> S
  S --> A[AXI-accessible agent queries]
  S --> C[Calendar/workspace projections]
  S --> P[Future permissioned mesh peers]
```

---

## Requirements

**Local source of truth**

- R1. MeshyCRM must preserve a local canonical record for contacts, relationships, events, services, and notes.
- R2. MeshyCRM must support importing or transforming existing Markdown relationship notes into structured records.
- R3. MeshyCRM must retain enough note context that structured extraction does not erase the narrative record.

**Relationship model**

- R4. MeshyCRM must represent people, organizations, teams, services, local tools, vendors, and projects when they carry relationship context.
- R5. MeshyCRM must express relationships between contacts, including teammate history, authorship, references, collaboration potential, and service ownership.
- R6. MeshyCRM must support important dates and reminders such as birthdays, anniversaries, follow-ups, and renewal-like service dates.

**Agent and automation access**

- R7. MeshyCRM must expose relationship context through AXI so agents can query structured records without parsing Markdown directly.
- R8. MeshyCRM must make filtering and categorizing through external automations natural, without depending on an in-app LLM.
- R9. MeshyCRM must return only context the caller is permitted to access when queried by an agent, automation, or future mesh peer.

**External surfaces**

- R10. MeshyCRM must treat Google Workspace, Google Calendar, and similar tools as import sources or projection targets rather than canonical stores.
- R11. MeshyCRM must let the user choose which facts, dates, or reminders should be projected into external tools.
- R12. MeshyCRM must avoid assuming that changes made in an external surface are authoritative unless the user intentionally imports them back.

**Mesh direction**

- R13. MeshyCRM must be designed around permissioned sharing so future instance-to-instance mesh behavior can exchange filtered information.
- R14. MeshyCRM must not send private source data to another instance when a filtered or derived representation is sufficient.
- R15. MeshyCRM must support the product expectation that data is protected in transit and at rest.

---

## Acceptance Examples

- AE1. **Covers R1, R2, R3.** Given a Markdown note about an old teammate, when the note is brought into MeshyCRM, then the app can create a contact, preserve the original note context, and record teammate history as structured relationship context.
- AE2. **Covers R4, R5.** Given a local service with configuration notes and a known GitHub author, when the service is represented in MeshyCRM, then the service can appear as a contact-like record connected to the author and relevant notes.
- AE3. **Covers R7, R8, R9.** Given an agent asks for upcoming relationship follow-ups through AXI, when MeshyCRM answers, then the agent receives structured permitted context without scraping Markdown.
- AE4. **Covers R10, R11, R12.** Given the user wants birthdays to appear in Google Calendar, when they project selected dates, then Google Calendar receives the chosen view while MeshyCRM remains the source of truth.
- AE5. **Covers R13, R14.** Given future mesh sharing with another instance, when the user allows only public professional context, then the peer receives that filtered context and not private notes.

---

## Success Criteria

- A solo operator can move meaningful relationship information out of loose Markdown into a reusable local record.
- An agent can query MeshyCRM through AXI for relationship context that would otherwise require repeated Markdown parsing.
- Google Workspace and Calendar can be used without becoming the canonical store.
- The first product slice clarifies how people, organizations, services, notes, dates, and relationships belong together.
- The product remains compatible with future permissioned mesh sharing without requiring mesh behavior in the initial slice.

---

## Scope Boundaries

### Deferred for later

- Full team CRM collaboration, including shared pipelines, team assignment, and multi-user sales management.
- Mesh-to-mesh sharing between instances.
- Rich Google Workspace or Calendar synchronization rules beyond selected import and projection behavior.
- Automated enrichment from third-party services beyond user-approved imports or automations.

### Outside this product's identity

- MeshyCRM is not an LLM chat interface for relationship questions.
- MeshyCRM is not a cloud-first CRM where the hosted service owns the primary record.
- MeshyCRM is not a generic note app that leaves all relationship structure implicit.

---

## Dependencies / Assumptions

- The initial user already has relationship knowledge in Markdown or similar local notes.
- AXI compatibility is a core product requirement, not an optional integration.
- External workspace tools are useful as views, reminders, or import sources, but not trusted as the sole authority.
- Permission and access-control concepts will matter even before full mesh sharing exists.

---

## Outstanding Questions

### Deferred to Planning

- What is the first practical import path from Markdown notes into structured records?
- What AXI command surface best supports contact, relationship, event, and service queries?
- How should user review work when imported notes produce uncertain or conflicting structured facts?
- Which external projection should be validated first: calendar dates, workspace contacts, or another surface?

---

## Sources / Research

- `AGENTS.md` captures the initial MeshyCRM product idea, including local-first CRM scope, AXI compatibility, services as contacts, mesh direction, encryption expectations, and no in-app LLM dependency.
- `IDEA.md` was empty during this brainstorm; the usable product seed came from `AGENTS.md` and the follow-up dialogue.
