# Answers for knowledge based questions

## The student can explain the concept of JSON Web Token (JWT) and its components (header, payload, signature)s
* **Corresponding Code / References:**
  - Token verification and extraction middleware: (backend/internal/http/middleware/jwt.go)
  - Unit tests validating claims, expiration, and signing: (backend/tests/jwt_test.go)

### Explanation:
A **JSON Web Token (JWT)** is a compact, self-contained, and URL-safe standard (RFC 7519) for securely transmitting information between parties as a JSON object. Because it is digitally signed, the information can be verified and trusted. JWTs are commonly used for authorization (e.g., after logging in, the user receives an access token that is included in subsequent requests to access protected resources).

A JWT is composed of three parts separated by dots (`.`): **Header**, **Payload**, and **Signature**.

1. **Header**
   - The header typically consists of two parts: the type of the token (which is `JWT`) and the signing algorithm being used (such as `HS256` or `RS256`).
   - *Example:*
     ```json
     {
       "alg": "HS256",
       "typ": "JWT"
     }
     ```
   - This JSON is Base64Url encoded to form the first part of the JWT.

2. **Payload**
   - The payload contains the claims. Claims are statements about an entity (typically, the user) and additional metadata.
   - Claims are categorized into three types:
     - **Registered claims:** Predefined claims that are recommended but not mandatory, providing useful, interoperable claims (e.g., `sub` for subject/user ID, `role` for user roles, `exp` for expiration time, `jti` for unique token ID).
     - **Public claims:** Can be defined at will by those using JWTs.
     - **Private claims:** Custom claims created to share information between parties that agree on using them.
   - *Example:*
     ```json
     {
       "sub": "1234567890",
       "name": "John Doe",
       "role": "customer",
       "exp": 1718136000
     }
     ```
   - This JSON is Base64Url encoded to form the second part of the JWT.

3. **Signature**
   - The signature is used to verify that the token has not been altered or tampered with along the way.
   - It is created by taking the encoded header, the encoded payload, a secret key known only to the server, and signing them using the algorithm specified in the header.
   - *Example calculation using HMAC-SHA256:*
     ```javascript
     HMACSHA256(
       base64UrlEncode(header) + "." +
       base64UrlEncode(payload),
       secret_key
     )
     ```
   - The signature forms the third part of the JWT.

### Analogy:
Think of a JWT as an **amusement park wristband** issued to a visitor:
* **Header:** The design/type of the wristband (e.g., "Standard Pass, VIP Hologram verification method"). It tells the ride operators how to inspect it.
* **Payload:** The print on the wristband itself (e.g., "Holder: Jane Doe, Access: All Rides, Expiration: 10:00 PM"). Anyone can read this text.
* **Signature:** The special holographic security stamp applied by the park staff using their proprietary stamp tool (the server's secret key). Security guards do not need to call the front office to verify if Jane is allowed in; they just look at the wristband and verify that the holographic stamp is genuine and matches the text. If Jane tries to write "+ FastPass" on the wristband herself, the signature verification fails because the stamp doesn't cover or match the altered text.

---

## The student can explain the chosen database's scalability features and how they support potential growth.
* **Corresponding Code / References:**
  - Database pool initialization: (backend/internal/repo/postgres.go)
  - Schema migrations / Indices: (backend/migrations)
  - Docker composition: (docker-compose.yml)

### Explanation:
The application uses **PostgreSQL** as its core relational database system. PostgreSQL offers robust scalability features to support the growth of the e-commerce platform across different fronts:

1. **Connection Pooling (`pgxpool`)**
   - The Go backend manages database connections using `pgxpool`. Opening and closing raw connections for every HTTP request is highly inefficient and creates CPU/memory overhead. A connection pool keeps a set of active connections open, reusing them across multiple concurrent request routines, which prevents database resource exhaustion during high-traffic spikes.

2. **Index Optimization**
   - Databases slow down as tables grow if they have to perform full-table scans. B-Tree indices are established on frequently queried and filtered fields (such as user emails, product categories, and product names) to ensure database lookups remain at $O(\log N)$ time complexity rather than $O(N)$.

3. **JSONB Document Storage for Flexible Attributes**
   - Products vary widely in attributes (e.g., clothing has sizes/colors, electronics have voltage/ports). Instead of using complex multi-table joins or EAV (Entity-Attribute-Value) models, PostgreSQL's `jsonb` column format is utilized. It allows structured, schemaless metadata to be stored directly in the `products` table. PostgreSQL supports indexing on `jsonb` fields (GIN indexes), which makes attributes queryable with high performance while retaining database simplicity.

4. **Horizontal and Vertical Scaling Options**
   - **Read Replicas:** Read queries (e.g., catalog browsing) far outnumber write queries (e.g., updating stock, creating orders) in e-commerce. PostgreSQL allows setting up read-only replication nodes to share the load.
   - **Partitioning:** Large tables like logs, order history, or audit logs can be partitioned (e.g., by date range) to keep query targets small and fast.

### Analogy:
Imagine scaling up a **large city library**:
* **Connection Pooling:** Like a queue of librarians waiting at the help desk. Instead of hiring a new temporary librarian every single time a visitor walks in and firing them when they leave, the library maintains a permanent staff of 10 librarians who immediately serve the next visitor in line.
* **Index Optimization:** Like the library card catalog or the index at the back of a textbook. Instead of walking through every single row of bookshelves to find a book about "PostgreSQL" (a full-table scan), you look at the index to get the exact aisle and shelf number instantly.
* **JSONB Document Storage:** Like storage bins with adjustable compartments. Instead of building rigid wooden slots designed only for a specific size of book, you have a flexible bin where you can toss miscellaneous items of any shape (clothing sizes, electronics voltage) and label the bin for quick sorting.
* **Read Replicas:** Like printing multiple copies of a popular daily newspaper. Rather than having a single original manuscript that thousands of readers must queue up to look at (overloading the primary database), you print and distribute duplicate copies (read replicas) for people to read simultaneously.

---

## The student can explain ACID properties and their importance in e-commerce database design.
* **Corresponding Code / References:**
  - Order creation and inventory transaction logic: (backend/internal/service/order_service.go)
  - Database schema constraint definitions: (backend/migrations)

### Explanation:
ACID is a set of properties that guarantee database transactions are processed reliably. In e-commerce, ensuring ACID compliance is critical to preventing issues like double-spending, negative inventory, or lost orders.

1. **Atomicity (Atomisuus) - "All or Nothing"**
   - **Concept:** A transaction must succeed completely or fail completely. If any operation within the transaction fails, the entire transaction is rolled back as if nothing happened.
   - **E-Commerce Example:** When checking out, the database must write a new order, charge the customer's payment, and decrement the inventory stock. If the payment fails or stock decrement fails, the order must not be saved, and any partial database changes must be rolled back.

2. **Consistency (Johdonmukaisuus) - "Rule Compliance"**
   - **Concept:** A transaction can only transition the database from one valid state to another, preserving all schema constraints, checks, unique keys, and foreign keys.
   - **E-Commerce Example:** A check constraint on the `products` table ensures `stock_qty >= 0`. If a transaction attempts to buy more items than are in stock, this constraint is violated, and the database rejects the transaction, maintaining consistency.

3. **Isolation (Eristyneisyys) - "Independent Execution"**
   - **Concept:** Concurrent transactions must execute in isolation from one another. The intermediate state of a transaction is invisible to other concurrently running transactions.
   - **E-Commerce Example:** If only one item remains in stock and two users click "Buy" at the exact same instant, the database isolates their transactions. The first transaction locks the product row, decrements the stock to 0, and commits. The second transaction, running in isolation, then sees the updated stock of 0 and is correctly rejected, preventing overselling.

4. **Durability (Pysyvyys) - "Permanent Storage"**
   - **Concept:** Once a transaction is committed, its changes are written to non-volatile storage (disk) and are guaranteed to persist even in the event of a system crash, power loss, or server failure.
   - **E-Commerce Example:** Once a customer completes their purchase and receives a confirmation page, the order records are durably committed to the database disk. Even if the database server loses power immediately after, the order remains intact when the server boots back up.

### Analogy:
Think of ACID as buying a physical cup of coffee at a busy **café**:
* **Atomicity:** You hand the cashier cash, and they hand you the cup of coffee. If you drop the money on the floor before they take it, or if they drop the coffee cup, the transaction is cancelled, and you both keep your original assets. You don't end up losing your money with no coffee.
* **Consistency:** The café has a rule: "No sales of items we don't have." The register physically blocks the cashier from scanning a pastry if the inventory count is zero, preventing the café from breaking its operational rules.
* **Isolation:** Two customers try to buy the last blueberry muffin at different registers simultaneously. The registers do not mix up the transactions. Register A locks the muffin, processes the sale, and commits it. Only after Register A is finished does Register B check the stock, find it empty, and tell the second customer it is sold out.
* **Durability:** The moment you buy the coffee, the sale is recorded in the printed cash register log book. Even if the café suffers a sudden blackout two seconds later, the written ledger remains on the counter, proving you paid for the coffee.

---

## The student can demonstrate and explain the search implementation, including database design and basic text search functionality.
* **Corresponding Code / References:**
  - Product repository queries: (backend/internal/repo/product_repo.go)
  - Security validation testing for search inputs: (backend/tests/security_input_validation_test.go)

### Explanation:
The search functionality is designed to provide both standard textual lookups and advanced relevance-ranked queries.

1. **Basic Text Search (`ILIKE`)**
   - For simple lookups, parameterized SQL `ILIKE` queries are executed to search for substring matches across the product's `name` or `description`.
   - *Example Query:* `SELECT * FROM products WHERE name ILIKE $1 OR description ILIKE $1`
   - Using parameterized inputs (`$1`) is critical to prevent SQL Injection (SQLi) vulnerabilities.

2. **Relevance-Ranked Full-Text Search (FTS)**
   - To provide high-quality results, the database utilizes PostgreSQL's native Full-Text Search engine.
   - The text in the `name` and `description` columns is converted into normalized search vectors (`to_tsvector`).
   - Queries are processed using `plainto_tsquery` to match user input tokens against these vectors.
   - Results are ranked by relevancy using `ts_rank`, ensuring that products where the search terms appear more frequently or in more prominent columns (like `name`) are sorted to the top.

### Analogy:
Imagine looking for articles in a collection of **cookbooks**:
* **Basic Text Search (`ILIKE`):** Like skimming a cookbook for the exact letter sequence "chili". You will find "Chili powder" and "Chili con carne," but you will miss "chile paste" or "chilies" due to spelling variations. It is a simple character-by-character search.
* **Full-Text Search (FTS):** Like a culinary expert index. When you search for "chili," the system understands word roots and synonyms, matching "chile" and "chilies" too. Furthermore, if you search for "spicy beef chili," FTS ranks the recipes based on relevance, presenting a recipe titled "Spicy Beef Chili" at the top of your list, while a general recipe that simply mentions "beef" or "chili" in its description is ranked lower.

---

## The student can explain their chosen architectural approach and justify how it aligns with their platform's scalability requirements.
* **Corresponding Code / References:**
  - Domain models (Decoupled representation): (backend/internal/domain)
  - Data access layer (Repositories): (backend/internal/repo)
  - Business rules layer (Services): (backend/internal/service)
  - API endpoint layer (Handlers): (backend/internal/http/handler)

### Explanation:
The backend architecture is structured around a **Layered Architecture / Clean Architecture** pattern. This enforces a strict separation of concerns, separating infrastructure details from business logic.

The layers are organized as follows:
1. **Domain Model Layer:** Defines core data structs and business entities (e.g., `Product`, `User`, `Order`) that are clean and independent of database or HTTP libraries.
2. **Repository (Data Access) Layer:** Responsible for database operations and interactions with PostgreSQL. This layer exposes interfaces that other layers depend on.
3. **Service (Business Logic) Layer:** Implements core business logic rules (e.g., password validation rules, OTP token generations, checking availability before checking out). It coordinates transactions and handles internal logic independent of transport protocols.
4. **Handler (Presentation / HTTP) Layer:** Handles incoming HTTP client requests, routes them, validates DTO inputs, parses cookies/headers, and maps service outputs to JSON formats.

### Scalability and Growth Alignment:
- **Maintainability & Testability:** Each layer can be tested in isolation. For instance, the business logic in the Service layer can be unit-tested by mocking database repositories without needing a real database connection.
- **Technology Decoupling:** If the database technology needs to change (e.g., moving a high-load log table to MongoDB or Elasticsearch), only the Repository layer implementation changes. The Service and Handler layers remain untouched because they interact through interfaces.
- **Independent Optimization:** High-frequency read handlers or heavy background processing worker services can be isolated and scaled or optimized individually without refactoring the entire codebase.

### Analogy:
Think of this architecture as the operation of a **busy restaurant**:
* **Handler (The Waiter):** Greets the customer, takes their order sheet, checks if they wrote down a valid table number (input validation), and brings the order to the kitchen. The waiter does not cook or know how to slaughter beef; they just handle the communication.
* **Service (The Chef):** Prepares the food based on the recipe (business logic). If a customer orders a burger, the chef knows the steps: grill the patty, toast the bun, add cheese. The chef doesn't know where the ingredients are bought; they just request them from the pantry.
* **Repository (The Pantry/Fridge Staff):** Knows exactly where the ingredients are stored. When the chef asks for "beef patty," the repository staff goes to the freezer (PostgreSQL) and retrieves it. If the restaurant switches from a freezer to a fresh local supplier (switching database technologies), only the pantry staff's methods change. The chef still receives the patty the same way.
* **Domain (The Menu and Standard Recipes):** The blueprint definitions of the food items (what constitutes a "burger" or an "order"). These rules are independent of the waitstaff or where the ingredients were bought.

---

## The student can explain their approach to testing, integration of automated tests, and usage of manual tests throughout the development process.
* **Corresponding Code / References:**
  - Complete backend test suite: (backend/tests)
  - Dev/Manual verification server: [Mailpit](http://localhost:8025)

### Explanation:
The development cycle employs a hybrid testing strategy combining automated and manual checks to ensure both structural code correctness and excellent real-world user experience.

1. **Automated Testing**
   - Automated tests are run inside local environments and CI/CD pipelines to verify that modifications do not break existing features. The automated tests are split into:
     - **Unit Tests:** Validate isolated logic. Examples include verifying JWT creation and claims correctness (backend/tests/jwt_test.go), password complexity check routines, and email format regular expressions (backend/tests/validation_test.go).
     - **Integration Tests:** Verify interactions between layers and external resources. This includes testing repository database queries (such as sorting, filtering, and token blacklisting) against a real test database instance, and routing tests utilizing Gin's HTTP response recorders (backend/tests/api_integration_test.go).
     - **Security Tests:** Specifically verify input handling boundaries, testing for SQL Injection resilience and input validation robustness under malformed data attacks (backend/tests/security_input_validation_test.go).

2. **Manual Testing**
   - Manual testing is used for features that are difficult or impractical to cover purely through backend automation:
     - **User Interface (UI/UX):** Browsing, verifying responsiveness, and checking loading states or error banners in the Next.js application.
     - **Third-Party Integrations:** Interacting with Google OAuth logins, which require user interaction with Google's consent screens.
     - **Notification Cycles:** Verifying email delivery layout, links, and flows (such as password recovery codes) using the local developer Mailpit inbox interface.

### Analogy:
Think of the testing strategy as building a **commercial airplane**:
* **Unit Tests:** Testing individual components in a lab before assembly. Engineers test a single wing flap motor, a cockpit indicator bulb, or a fuel valve on a test bench to ensure it operates under exact voltage limits.
* **Integration Tests:** Testing how components work together. Once the engine is connected to the fuel lines, engineers test if fuel flows correctly from the wing tanks to the engine when the cockpit throttle is moved.
* **Security Tests:** Stress-testing structural limits and lock systems. Engineers pressure-test the cabin walls and verify that the cockpit door cannot be opened from the outside under any simulated intrusion scenario.
* **Manual Tests:** The test pilot taking the fully assembled plane for a test flight. They sit in the cockpit to check if the seat controls are comfortable, if the windshield provides good visibility under rain, and if the boarding stairs align perfectly at the gate.
