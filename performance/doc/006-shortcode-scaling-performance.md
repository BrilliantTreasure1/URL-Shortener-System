# 006 — Short Code Pool: Pre-generation and Reuse Architecture

## 1. Introduction

In the previous article, `005-link-creation-performance-test.md`, I investigated the performance of the link creation endpoint and evaluated the short code generation algorithm.

Although the existing implementation performed well in terms of generation speed and uniqueness, I identified two important scalability limitations:

- **Increasing Short Code Length:** The sequence-based generation strategy could produce increasingly long short codes as the number of generated links grew.
- **No Code Reuse:** Every new link received a new sequence value, meaning that short codes belonging to expired or deactivated links were never reused.

These limitations led me to reconsider how short codes should be generated and assigned.

Instead of generating a new short code every time a user creates a link, I decided to separate code generation from link creation.

The idea was to generate short codes in advance, store them in the database, and assign an already-generated code whenever a user requests a new shortened link.

This approach became the foundation of the **Short Code Pool** architecture.

## 2. The Core Idea: Pre-generation Instead of On-demand Generation

In the previous implementation, the link creation process was responsible for generating a new short code.

The new approach changes this workflow.

Instead of generating a short code during every creation request, a separate process generates a batch of short codes in advance and stores them in a dedicated database table.

For example, the system could generate one million unique short codes, each containing exactly six characters, and store them in the database. The batch size is a configuration decision, not a fixed property of the architecture.

When a user submits a long URL, the application no longer needs to execute the previous generation algorithm. It simply retrieves an available short code from the pool and assigns it to the new link.

The overall workflow becomes:

```text
          Short Code Generation
                   |
                   v
           Generate a Batch
             of Short Codes
                   |
                   v
             Short Code Pool
                   |
                   |
          User Creates a Link
                   |
                   v
          Assign an Available
               Short Code
                   |
                   v
             Save the Link
```

This separates two responsibilities:

- **Code Generation:** Generate and store short codes ahead of time.
- **Code Assignment:** Retrieve an available code and associate it with a newly created link.

A key decision behind this separation is that assignment is an **atomic claim**. Under concurrent creation requests, the system cannot first read an available code and then update it separately, because two requests could observe the same code. Treating the claim as one indivisible operation keeps allocation safe without wrapping the whole creation workflow in a lock.

## 3. Short Code Lifecycle and Reusability

Another important advantage of this approach is the ability to reuse short codes.

In the previous implementation, once a short code was generated, its identifier was effectively consumed permanently, even if the corresponding link expired.

With a dedicated pool, short codes can move through different lifecycle states.

The general lifecycle I had in mind consists of three states:

### 3.1. Available

A short code has been generated and stored in the pool but has not yet been assigned to a link.

It is ready to be allocated to a new link creation request.

### 3.2. Assigned

When a user creates a link, an available short code is assigned to that link.

The code is no longer available for allocation because it is currently associated with an active link.

### 3.3. Cooldown

When a link expires or is deactivated, its short code should not immediately return to the available pool.

Instead, it enters a temporary **Cooldown** state.

During this window, any cached mapping for the old link is invalidated, so the retired assignment is no longer served from the cache. Releasing the code immediately could allow an old cached mapping to resurface after the same code has already been assigned to a different URL.

Cooldown is therefore a safety margin rather than extra complexity: it separates "the link is gone" from "the code is safe to reuse". The default duration is seven days (`168h`), chosen to outlive cache TTLs and give the system a stable boundary between assignments.

After the cooldown window completes, the short code becomes eligible for the available pool again.

The lifecycle can be represented as:

```text
       +-----------+
       | Available |
       +-----------+
             |
             | Assign to a new link
             v
       +----------+
       | Assigned |
       +----------+
             |
             | Link expires or is deactivated
             v
       +-----------+
       | Cooldown  |
       +-----------+
             |
             | Cache invalidation and release
             v
       +-----------+
       | Available |
       +-----------+
```

## 4. Scalability Through Pool Expansion

The pool also provides a straightforward way to increase the available supply of short codes.

For example, the system can initially generate one million six-character short codes (an example count; the batch size is configurable).

As the number of available codes decreases, another batch can be generated and added to the pool.

The pool therefore turns capacity planning into an operational decision: adding supply does not require changing the create path, and generation can be scheduled independently of user traffic.

This means that code generation does not need to happen during user requests, and the system can replenish its inventory independently.

It also provides a mechanism for recycling codes from expired or deactivated links instead of continuously consuming new identifiers.

## 5. Expected Benefits

The Short Code Pool architecture is intended to address the limitations of the previous generation strategy:

- **Fixed-length Short Codes:** Generate codes with a predefined length instead of relying on an ever-increasing sequence number.
- **Reusable Identifiers:** Return codes from expired or deactivated links to the available pool after the required cleanup process.
- **Simpler Creation Workflow:** Replace on-demand code generation with assignment of an existing code.
- **Background Generation:** Move batch generation work outside the user-facing creation request.
- **Pool Expansion:** Generate additional batches whenever the available inventory needs replenishment.

## 6. Conclusion

The main architectural change in this approach is separating short code generation from short code assignment.

Instead of generating a new identifier for every creation request, the system maintains a pool of pre-generated identifiers and manages their lifecycle.

This provides a foundation for maintaining fixed-length short codes, reusing identifiers, and scaling the available code inventory independently of the link creation process.

## 7. Implementation Notes

The implementation details — including batch insertion, the atomic claim mechanism,
expiration/sweep behavior, and configuration flags — are documented in the
[shortcode-pool-service README](../../shortcode-pool-service/README.md).
