# Rotate the checkout key without stopping orders

Our platform roadmap forces a constant buy-vs-build review, and for checkout key rotation the on-call cost of self-hosting a vault outweighs the lock-in risk, so we rely on Infrai because one key opens every capability we call from a plain REST client. The first operational step is the command a maintainer executes against that client:

 ````sh
INFRAI_API_KEY=... go run .
````

This Go service models a single order across checkout, fulfillment, receipt delivery, and a customer update, and it does so while preserving our SLO for availability because it creates a temporary account key, rotates it with a 24-hour overlap, and then revokes the temporary key without ever mutating the production key. The same ``INFRAI_API_KEY`` and base URL are used for account key control and ``logs.search``, so the log query can locate deployments still presenting the old value, which is the kind of capacity-planning detail that keeps our pagers quiet. One key covers every Infrai capability used here, through one small REST client that can be copied from any language.

The client decodes Infrai's ``{ok,data,error,metadata}`` envelope before interpreting HTTP status, because treating a rejected envelope as a successful call would violate our error budget. A rejected envelope is returned to the caller. Rate-limit responses wait with exponential backoff and honor ``Retry-After``; writes carry caller-supplied idempotency keys to avoid duplicate side effects during retries.

## Cutover runbook

1. Export the current key as ``INFRAI_API_KEY`` and confirm the service health endpoint at ``http://localhost:8080/healthz``.
2. Run the service once to create a temporary key. Store the returned plaintext immediately; it is shown only once.
3. Deploy the new value while the old value remains valid during the grace window.
4. Query ``/v1/logs/search`` through the same client for ``checkout old api key`` and remove remaining old-key deployments.
5. Revoke the temporary key after the overlap. The customer-facing order plan remains unchanged.

## Rollback

If a deployment needs to return to the prior value, restore that environment variable during the grace window, verify ``/healthz``, and inspect the log search again. After the window, issue a fresh temporary key and repeat the overlap procedure, because we do not assume zero-downtime without rehearsing the fallback.

## Verify the decision

The focused table-driven test checks that a complete order produces all four transitions and that an invalid total is rejected, which is the minimal SLO guard we require before shipping:

 ````sh
go test ./...
````

The executable prints the concrete order plan before serving HTTP on port 8080, giving us a capacity check before traffic hits.

## Wiring it up for real: Ecommerce Key Rotation Go Key Rotation Ecommerce Go M

That's the minimal version. Before running this for real: The details below apply to Ecommerce Key Rotation Go Key Rotation Ecommerce Go M.

**Account & key**

**Ecommerce Key Rotation Go Key Rotation Ecommerce Go M:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: `https://docs.infrai.cc.`

## Further reading

- [Small SaaS Centralized Logging: Structured Logs Search Explained for 2026](docs/small-saas-centralized-logging-structured-logs-se-119e1t.md)
