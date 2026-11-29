# Server-authoritative player records

The current online layer keeps opaque private cloud-save slots and client-owned progression. A future `online/records` store can add typed JSON records with owner/public reads, owner/server writes, versions for conditional updates and atomic multi-record transactions. Use records for server-validated economy and progression; use cloud save for private opaque client state.
