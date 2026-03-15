**Timeline Example:**
```
Limit: 100 requests per minute
Refill rate: 100/60 = 1.67 tokens/second

0:00 → Bucket: 100 tokens (full)
      User sends 50 requests
      → Takes 50 tokens
      → Remaining: 50 tokens

0:01 → Refill: +1.67 tokens
      → Remaining: 51.67 tokens

0:10 → Refill: +16.7 tokens (10 * 1.67)
      → Remaining: 66.7 tokens

0:30 → Refill: +50 tokens (30 * 1.67)
      → Remaining: 100 tokens (capped at limit!)

User sends 150 requests at 0:35:
→ First 100: ✅ Allowed
→ Next 50: ❌ Blocked (bucket empty!)
```

---

**Why This Is Better Than Simple Counter:**
```
Simple Counter (bad):
Minute 1: 100 requests → Allowed
Minute 2: 100 requests → Allowed
At 1:59: 100 requests → Allowed
At 2:01: 100 requests → Allowed
Total in 2 seconds: 200 requests! ❌

Token Bucket (good):
At 1:59: 100 requests → Takes 100 tokens (0 left)
At 2:00: +1.67 tokens (1 second passed)
At 2:01: +3.34 tokens (2 seconds passed)
Request: Only 3 allowed! ✅

Smooth rate limiting!
```



-----Step-by-Step Flow--------

Request: GET /api/test

Step 1: Logger middleware
→ Logs: "Request received"
→ Calls: next.ServeHTTP() → Goes to RateLimit

Step 2: RateLimit middleware
→ Checks: Redis counter
→ Decision: Allow or block
→ If allowed: Calls next.ServeHTTP() → Goes to Handler

Step 3: Handler
→ Processes: Business logic
→ Returns: Response

Step 4: Back through middleware
→ RateLimit: (nothing on return)
→ Logger: Logs "Request completed in 45ms"

Response sent!




Your project follows:

internal/
├── domain/         → Business rules
├── limiter/        → Algorithms
├── storage/        → Data access
├── middleware/     → HTTP layer
└── handler/        → API endpoints

Why this structure?
```

---

### **Separation of Concerns:**
```
domain/:
- Pure business logic
- No dependencies
- Testable without Redis/HTTP

limiter/:
- Algorithm implementations
- Can swap algorithms easily
- Independent of storage

storage/:
- Only talks to Redis
- Can swap to PostgreSQL later
- Just implement same interface

middleware/:
- HTTP-specific
- Can move to gRPC easily
- Business logic unchanged

handler/:
- Admin API
- Simple CRUD
- Calls storage layer
```