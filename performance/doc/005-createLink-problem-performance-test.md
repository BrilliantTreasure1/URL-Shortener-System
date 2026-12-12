# 005 — Link Creation: Implementation and Performance Testing

## 1. Introduction

After evaluating the performance of the URL resolution endpoint, I moved on to the link creation process.

Unlike the resolve endpoint, which is primarily read-oriented, link creation is a write operation that requires generating a unique short code and persisting the new record in the database.

As discussed in `004-database-selection-and-storage-engine-design.md`, this project is designed around a read-heavy workload. My expected workload is approximately 100 reads for every write.

Therefore, I do not expect the creation endpoint to achieve the same request rates as the resolve endpoint. However, it is still important to understand how efficiently it handles incoming requests, how much time each operation consumes, and whether it encounters errors under load.

This article explores the current short code generation strategy, its performance under load, and a scalability limitation I discovered during the investigation.

## 2. Short Code Generation Strategy

When a user submits a long URL to create a shortened link, the application follows this process:

1. Request a new sequence number from PostgreSQL.
2. Pass the sequence number to the short code generation function.
3. Generate a set of random characters.
4. Combine the sequence-based value with the randomly generated characters to produce the short code.
5. Insert the generated short code and original URL into PostgreSQL.

The sequence number provides a unique component for each generated code, while the random characters make the resulting short codes less predictable.

This approach was designed to address two requirements:

- **Uniqueness:** Avoid repeatedly querying the database to check whether a generated short code already exists.
- **Performance:** Generate short codes without relying on a trial-and-error process that repeatedly generates and checks new values.

By using a database sequence, the application can obtain a new identifier and generate a short code directly, rather than performing additional existence checks for every creation request.

## 3. Performance Testing Setup

To evaluate the creation endpoint independently, I created a new k6 test file specifically for the link creation process.

I also added OpenTelemetry instrumentation to the database query operations and the short code generation function.

This allows me to investigate not only the overall request latency but also how much time is spent in individual operations.

The initial test range was set between 30 and 300 RPS to observe how the application behaves under increasing write traffic.

## 4. Performance Test Results

The following results were collected during the initial load tests:

| RPS | P50 | P90 | P99 | Error Rate |
|---:|---:|---:|---:|---:|
| 30 | 37.08 ms | 110.94 ms | 290.80 ms | 0.05% |
| 50 | 50.28 ms | 134.42 ms | 327.63 ms | 0.03% |
| 100 | 49.42 ms | 125.83 ms | 354.79 ms | 0.01% |
| 150 | 51.11 ms | 142.64 ms | 344.79 ms | 0.01% |
| 200 | 53.29 ms | 183.73 ms | 384.90 ms | 0.00% |
| 250 | 70.31 ms | 191.66 ms | 370.18 ms | 0.00% |
| 300 | 85.86 ms | 356.10 ms | 746.46 ms | 0.00% |

The application successfully handled the tested request rates up to 300 RPS, with very low reported error rates.

However, latency increased as the request rate grew, particularly at the higher percentiles. At 300 RPS, P99 reached 746.46 ms, indicating that some requests took considerably longer than the median request.

## 5. Investigating Request Latency with Jaeger

After collecting the initial results, I used Jaeger to inspect the distributed traces and identify where the creation endpoint was spending most of its time.

The traces showed that most of the request processing time was spent during database operations, particularly when persisting the newly generated link.

In comparison, the sequence retrieval and short code generation operations took only microseconds.

This was an important observation: the short code generation algorithm itself was not a significant source of latency in the tested workload. Most of the time was consumed by database operations.

The results also showed that the generation process was lightweight enough to avoid becoming a bottleneck at the tested request rates.

## 6. A Scalability Limitation in the Current Generation Strategy

Although the current implementation performed well in terms of generation speed and uniqueness, further analysis revealed a potential scalability limitation.

The sequence number continuously increases as new links are created. As the number of stored links grows, the sequence-based portion of the generated short code also becomes larger.

For example, when the database has generated approximately one billion sequence values, the next identifier will be around one billion.

Combining an increasingly large sequence-based value with the random characters can eventually produce longer short codes.

This conflicts with one of the original goals of the project: keeping short codes compact, ideally within a range of approximately 3 to 6 characters.

There is also another limitation: the current approach does not reuse identifiers from expired or deleted links. Every new link receives a new sequence value, meaning that previously used identifiers are not recycled.

Therefore, while the current strategy provides a straightforward way to generate new identifiers, it does not address identifier reuse or guarantee that short code length will remain within the desired range as the system grows.

## 7. Conclusion and Next Steps

The initial performance tests showed that the link creation endpoint could handle request rates up to 300 RPS with very low reported error rates.

Jaeger traces also confirmed that sequence retrieval and short code generation were extremely lightweight operations compared with database persistence.

However, the investigation revealed a design limitation that is not immediately visible in performance measurements: the sequence-based generation strategy can cause short codes to grow over time.

The current implementation addresses generation speed and identifier uniqueness, but it does not provide a long-term solution for maintaining compact short codes or reusing identifiers.

I will investigate alternative approaches to address these limitations and document the resulting design in the next article.