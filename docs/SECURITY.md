# Preview security boundary

Synthetic data only; process-local memory, no production credentials or external provider calls. Server requires explicit preview mode and binds loopback. Host, content type, request size, origin and revision checks are development safeguards, not production authorization. No real data, public deployment, or remote access. Production requires qualified identity, workspace isolation, durable storage, TLS, rate controls, revocation, audit, attachment protection, privacy and recovery testing. No live Plane data is copied or modified.
