# 0008 — Enterprise identity: MFA, OIDC/SAML SSO

**Status:** Accepted · 2026-11-28

## Decision
- All plans: local accounts (argon2id) with optional TOTP MFA. Tenants may
  **enforce MFA** per role; it is always enforced for Owner/Admin on Business
  and Enterprise.
- Enterprise: SSO through **OIDC and SAML 2.0** per tenant (`sso` module).
  IdP groups map to roles and branch scopes; just-in-time provisioning; a
  local break-glass owner account cannot be disabled.
- Cashiers authenticate with a PIN on a registered exe terminal, or through
  their existing back-office session on the nav POS; PINs are argon2id-hashed.
- Session policies (lifetime, idle timeout, concurrent sessions) and IP
  allow-lists are tenant settings.
- SCIM provisioning is deferred to post-v1.
