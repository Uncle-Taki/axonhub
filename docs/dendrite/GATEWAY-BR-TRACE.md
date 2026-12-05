# Business acceptance ledger

Source: [historical business checklist](https://github.com/Uncle-Taki/heimdelus/blob/a4951c0f120916c78b451c915409d25dae72b775/docs/dendrite/reviews/03-business-checklist.md). Each ID and requirement below comes from its original row. Carry the original qualifiers and approved exclusions forward. These are planning/test assignments, not completed results. At implementation, append the versioned requirement, disposition, evidence, identity of approving owner and verification date without overwriting history. For keys, reveal, data provenance or native enforcement record both original and amended outcomes. Rows with multiple scopes require all applicable proof. Use the companion plan for the substantive F and journey acceptance tests.

| Source ID / line | Customer requirement | Historical trace | Assigned stages | G9 disposition to establish |
|---|---|---|---|---|
| BR04-001 / L63 | Zharfa can onboard a new B2B customer. | F03 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR04-002 / L64 | Each customer is assigned exactly one project. | F03 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR04-003 / L65 | Each customer has an assigned administrator. | F03 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR04-004 / L66 | Each customer receives access to its allocated upstream resources. | F03/F08/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR04-005 / L67 | The customer's permitted channels and models are clearly defined. | F03/F08/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR04-006 / L68 | The customer administrator can access the panel after onboarding. | F02/F03 | G0, G1, G2, G9 | Review against original text and applicable signed amendment at G9. |
| BR04-007 / L69 | The customer cannot access another customer's project. | F02/F03/F08/F10 | G0, G1, G2, G4, G6, G7, G9 | Review against original text and applicable signed amendment at G9. |
| BR04-008 / L70 | Initial onboarding may be performed manually by Zharfa administrators. | F03 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR05-001 / L76 | Customers can authenticate using their mobile number. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-002 / L77 | Customers can receive an SMS verification code. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-003 / L78 | Customers can verify their identity using the received code. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-004 / L79 | Customers can request another verification code within the permitted resend policy. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-005 / L80 | Expired or incorrect verification codes do not grant access. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-006 / L81 | Customers can access the panel after successful authentication. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-007 / L82 | Disabled or unauthorized accounts cannot access the panel. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-008 / L83 | Customers can remain authenticated according to the platform's session policy. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-009 / L84 | Customers can log out. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-010 / L85 | Customers do not need a separate AxonHub login. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR05-011 / L86 | Customers do not need to manage separate authentication credentials for the APIaaS panel. | F01/F02 | G0, G9 | Review against original text and applicable signed amendment at G9. |
| BR06-001 / L96 | View total request count. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-002 / L97 | View today's request count. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-003 / L98 | View weekly request count. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-004 / L99 | View monthly request count. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-005 / L100 | Compare current-week consumption with the previous week. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-006 / L101 | View successful request count. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-007 / L102 | View failed request count. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-008 / L103 | View overall request success rate. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-009 / L107 | View total input token consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-010 / L108 | View total output token consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-011 / L109 | View cached token consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-012 / L110 | View daily consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-013 / L111 | View weekly consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-014 / L112 | View monthly consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-015 / L113 | View all-time consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-016 / L114 | View daily consumption trends. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-017 / L118 | View consumption costs when pricing information is available. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-018 / L119 | View historical cost trends when pricing information is available. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-019 / L120 | View remaining upstream quota or balance when the provider makes this information available. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-020 / L121 | Clearly distinguish unavailable information from zero consumption or zero remaining balance. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-021 / L125 | Every statistic belongs exclusively to the authenticated customer's project. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-022 / L126 | Customer statistics never include another customer's consumption. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-023 / L127 | Project totals include the relevant project and personal API keys. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR06-024 / L128 | Archived or disabled API keys do not cause historical consumption to disappear. | F05/F06/F15/F17 | G1, G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR07-001 / L132 | The customer can view their assigned project. | F03/F04 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR07-002 / L133 | The customer can view the project name. | F03/F04 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR07-003 / L134 | The customer can view the project description. | F03/F04 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR07-004 / L135 | The customer can view the project status. | F03/F04 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR07-005 / L136 | The customer can view creation and update dates. | F03/F04 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR07-006 / L137 | The customer understands which project their resources belong to. | F03/F04 | G1, G2 | Review against original text and applicable signed amendment at G9. |
| BR08-001 / L149 | Customers can list their assigned channels. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-002 / L150 | Customers can search their assigned channels. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-003 / L151 | Customers can view channel names. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-004 / L152 | Customers can view provider information. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-005 / L153 | Customers can view channel availability and status. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-006 / L154 | Customers can view supported models. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-007 / L155 | Customers can view relevant channel creation information. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-008 / L156 | Customers can view provider quota information when available. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-009 / L160 | Customers can disable an assigned channel for their own consumption. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-010 / L161 | Customers can re-enable a previously disabled assigned channel. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-011 / L162 | Disabling a channel prevents the customer's applicable API keys from using it. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-012 / L163 | Re-enabling a channel restores access only if Zharfa still permits it. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-013 / L164 | Customers cannot enable channels that were never allocated to them. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-014 / L165 | Customers cannot override a channel disabled by Zharfa. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-015 / L166 | Customer channel changes do not affect other customers. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-016 / L167 | Disabling every permitted channel must not accidentally restore unrestricted access. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-017 / L171 | Customers cannot view upstream provider credentials. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-018 / L172 | Customers cannot modify upstream provider credentials. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR08-019 / L173 | Customers cannot access another customer's assigned channels. | F07/F08/F17 | G1, G2, G4, G6, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR09-001 / L181 | Customers can view available models. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-002 / L182 | Customers can search models by name or identifier. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-003 / L183 | Customers can view model names and identifiers. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-004 / L184 | Customers can view model developers. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-005 / L185 | Customers can view model types. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-006 / L186 | Customers can view supported capabilities, including tool calling where applicable. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-007 / L187 | Customers can view model availability and status. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-008 / L188 | The available model catalog reflects the customer's actual permitted resources. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-009 / L192 | Customers can enable or disable permitted models for their own consumption. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-010 / L193 | Customers can customize the set of models available to their project. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-011 / L194 | Customers cannot enable models outside their allocated entitlement. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-012 / L195 | Customers cannot override models disabled by Zharfa. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-013 / L196 | Model restrictions apply to existing project API keys. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-014 / L197 | Model restrictions apply to existing personal API keys. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-015 / L198 | Newly created API keys inherit the current customer model policy. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-016 / L199 | Disabled models cannot be consumed by the customer's API keys. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-017 / L200 | Customer model changes do not affect other customers. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR09-018 / L201 | Disabling every permitted model must not accidentally grant access to all models. | F09/F10 | G1, G2, G4, G6, G7 | Review against original text and applicable signed amendment at G9. |
| BR10-001 / L211 | Customers can list their authorized API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-002 / L212 | Customers can search API keys by name. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-003 / L213 | Customers can view project API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-004 / L214 | Customers can view personal API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-005 / L215 | Customers can identify keys belonging to themselves. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-006 / L216 | Customers can view key names and identifiers. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-007 / L217 | Customers can view key types. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-008 / L218 | Customers can view key ownership or creator information where applicable. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-009 / L219 | Customers can view key status. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-010 / L220 | Customers can view creation and update dates. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-011 / L221 | Customers can navigate large key collections using pagination. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-012 / L225 | Customers can generate multiple project API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-013 / L226 | Customers can assign descriptive names to project API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-014 / L227 | Customers can distribute project keys among employees, applications, and services. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-015 / L228 | Project keys belong exclusively to the customer's project. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-016 / L229 | Project keys respect the customer's channel and model restrictions. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-017 / L230 | Consumption is recorded independently for each project key. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-018 / L234 | Customers can create personal API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-019 / L235 | Personal API keys have a genuine individual owner. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-020 / L236 | Personal keys are distinguishable from project keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-021 / L237 | Customers can identify and manage their own personal keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-022 / L238 | Personal key ownership is respected during viewing, management, and disclosure. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-023 / L239 | Personal keys respect the customer's project, channel, and model restrictions. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-024 / L240 | Consumption is recorded independently for each personal key. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-025 / L244 | Customers can create API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-026 / L245 | Customers can rename API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-027 / L246 | Customers can enable API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-028 / L247 | Customers can disable API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-029 / L248 | Customers can archive or revoke API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-030 / L249 | Disabled or revoked keys cannot consume LLM services. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-031 / L250 | Historical usage remains available after a key is disabled or archived. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-032 / L254 | API key values are masked by default. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-033 / L255 | Authorized customers can reveal newly created API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-034 / L256 | Authorized customers can reveal existing API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-035 / L257 | Authorized customers can reveal an existing key more than once. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-036 / L258 | Customers can copy revealed API keys. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-037 / L259 | Unauthorized users cannot reveal API key values. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-038 / L260 | Customers cannot reveal API keys belonging to other customers. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-039 / L261 | Personal API key disclosure respects individual ownership. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-040 / L267 | Customers can restrict an API key to specific IP addresses. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-041 / L268 | Customers can restrict an API key to permitted IP address ranges. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-042 / L269 | Customers can enable or disable IP restrictions. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-043 / L270 | Customers can update existing IP restrictions. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR10-044 / L271 | Requests originating outside the permitted IP policy are rejected. | F11/F12/F13/F14 | G3, G4, G6, G9 | Review against original text and applicable signed amendment at G9. |
| BR11-001 / L275 | Customers can view consumption separately for each API key. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-002 / L276 | Customers can identify which keys are consuming the most resources. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-003 / L277 | Customers can view authorized project key consumption. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-004 / L278 | Customers can view authorized personal key consumption. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-005 / L279 | Customers can view historical consumption. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-006 / L280 | Customers can distinguish consumption among different applications or teams using separate API keys. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-007 / L281 | Per-key consumption contributes correctly to the overall customer dashboard. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR11-008 / L282 | Customers cannot access another customer's consumption records. | F15/F05/F06 | G4, G7, G8 | Review against original text and applicable signed amendment at G9. |
| BR12-001 / L294 | Customers can view their full name. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-002 / L295 | Customers can view their email address. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-003 / L296 | Customers can view their mobile number. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-004 / L297 | Customers can view their current business role. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-005 / L298 | Customers can update their name where supported. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-006 / L299 | Customers can update their email through the approved account-management process where supported. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-007 / L300 | Customers can view their last successful login time if reliable information is available. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR12-008 / L301 | Customers can log out. | F16/F18 | G0, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-001 / L309 | Customer A cannot view Customer B's project. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-002 / L310 | Customer A cannot view Customer B's API keys. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-003 / L311 | Customer A cannot reveal Customer B's credentials. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-004 / L312 | Customer A cannot modify Customer B's API keys. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-005 / L313 | Customer A cannot view Customer B's consumption. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-006 / L314 | Customer A cannot modify Customer B's channel access. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-007 / L315 | Customer A cannot modify Customer B's model access. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-008 / L316 | Customer A cannot access resources outside its allocated entitlement. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-009 / L317 | Customer actions cannot interrupt another customer's service. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-010 / L318 | Customers cannot elevate themselves to Zharfa platform administrators. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-011 / L319 | Customers cannot obtain internal management credentials. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR13-012 / L320 | Customers cannot obtain upstream provider credentials. | F02/F03/F08/F10/F11/F12/F14/F15 | G0, G1, G2, G3, G4, G6, G7, G8, G9 | Review against original text and applicable signed amendment at G9. |
| BR14-001 / L328 | No Organization entity or Organization Administrator role. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-002 / L329 | No multiple projects per B2B customer. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-003 / L330 | No organization-wide project management. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-004 / L331 | No customer-controlled project creation or deletion. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-005 / L332 | No customer-controlled dashboard member administration. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-006 / L333 | No custom role creation. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-007 / L334 | No arbitrary permission assignment. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-008 / L335 | No customer-controlled ownership transfer. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-009 / L336 | No customer-controlled global account suspension or deletion. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-010 / L337 | No customer-controlled upstream credential management. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-011 / L338 | No global channel configuration management. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-012 / L339 | No global model creation, deletion, or archival. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-013 / L340 | No advanced customer-editable routing configuration. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-014 / L341 | No customer-facing service account management. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-015 / L342 | No advanced customer-editable API key profiles. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-016 / L343 | No API key secret-value searching. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-017 / L344 | No permanent resource deletion that removes required historical usage. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-018 / L345 | No separate API key recipient management entity. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-019 / L346 | No detailed channel health scoring. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-020 / L347 | No channel weight management. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-021 / L348 | No model association count requirement. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-022 / L349 | No per-channel success-rate dashboard. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-023 / L350 | No mobile-number changes inside the panel. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-024 / L351 | No detailed login location or login-history management. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-025 / L352 | No new commercial billing or shared-credit enforcement system. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR14-026 / L353 | No mandatory separate AxonHub authentication flow. | Approved exclusions | G0 / G9 | Retain approved exclusion; verify boundary. |
| BR15-001 / L361 | Customer-specific enabling and disabling of assigned upstream channels. | F08/F10/F12/F14 | G1, G2, G3, G4, G6, G7, G9 | Review against original text and applicable signed amendment at G9. |
| BR15-002 / L362 | Customer-wide custom model access policies. | F08/F10/F12/F14 | G1, G2, G3, G4, G6, G7, G9 | Review against original text and applicable signed amendment at G9. |
| BR15-003 / L363 | Personal API keys with genuine ownership semantics. | F08/F10/F12/F14 | G1, G2, G3, G4, G6, G7, G9 | Review against original text and applicable signed amendment at G9. |
| BR15-004 / L364 | Repeated disclosure of existing API keys to authorized users. | F08/F10/F12/F14 | G1, G2, G3, G4, G6, G7, G9 | Review against original text and applicable signed amendment at G9. |
| BR17-001 / L442 | Authenticate and access the dashboard. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-002 / L443 | Understand their allocated resources. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-003 / L444 | Manage their assigned channel access. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-004 / L445 | Manage their permitted model access. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-005 / L446 | Generate project API keys. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-006 / L447 | Generate personal API keys. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-007 / L448 | Distribute API access among teams and applications. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-008 / L449 | Retrieve existing API keys when authorized. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-009 / L450 | Restrict and revoke API keys. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-010 / L451 | Monitor individual API key consumption. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-011 / L452 | Monitor overall customer consumption. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-012 / L453 | Manage supported personal profile information. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
| BR17-013 / L454 | Perform all these operations without accessing or affecting another customer's resources. | Business completion | G0 / G9 | Review against original text and applicable signed amendment at G9. |
