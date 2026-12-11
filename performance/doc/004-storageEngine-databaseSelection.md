# 004 — Database Selection and Storage Engine Design

## 1. My Storage Engine Requirements

When designing the storage layer for this URL Shortener, I wanted a storage engine that could combine the performance benefits of memory with the durability and reliability of disk-based storage.

The workload characteristics of this project played an important role in this decision.

A URL Shortener is primarily a read-heavy system. In my expected workload, a link might be written once and resolved hundreds of times. This means read performance is significantly more important than optimizing every individual write operation.

Based on these requirements, I focused on several storage engine characteristics.

### 1.1. Memory Performance and Disk Durability

I wanted frequently accessed data to benefit from memory-based caching while keeping persistent data safely stored on disk.

This combination allows the database to serve frequently accessed records efficiently without sacrificing durability.

### 1.2. Write-Ahead Logging (WAL) and Durability

Durability was another important requirement.

I wanted the database to be able to recover committed data after unexpected failures, such as a container crash or process termination.

PostgreSQL's Write-Ahead Logging (WAL) provides this capability. Instead of relying only on writing modified data pages directly to their final locations, PostgreSQL records changes in the WAL before the corresponding data pages are written.

With appropriate durability settings, WAL records are flushed to persistent storage using mechanisms such as `fsync()` before a transaction is acknowledged as committed.

This is particularly important for satisfying the **Durability** property of ACID.

### 1.3. B-Tree Indexing and Read Performance

Another major requirement was efficient record retrieval.

I needed a storage engine that could efficiently locate a specific link among potentially millions or even billions of stored records.

PostgreSQL's B-tree indexes provide an effective solution for this workload.

By creating an index on `short_code`, the database can locate a link without performing a full table scan.

Furthermore, with an appropriate index and when PostgreSQL's visibility requirements are satisfied, an index-only scan can retrieve the required data directly from the index without accessing the corresponding heap pages.

This can reduce disk page access and improve lookup performance.

### 1.4. Accepting Write Amplification

I was willing to accept additional write overhead in exchange for efficient read performance.

For example, modifying a small amount of data may involve writing an entire database page rather than only the modified bytes. This is a trade-off I consider acceptable for a workload where reads significantly outnumber writes.

In other words, I prioritized efficient data retrieval over minimizing the physical cost of every write operation.

### 1.5. Checkpoints and Recovery

PostgreSQL's checkpoint mechanism was another factor in my decision.

Checkpoints periodically ensure that modified data pages are written from shared memory to their corresponding data files. They also establish recovery points that help limit how much WAL needs to be replayed after a crash.

This provides a mechanism for managing the relationship between WAL records and the actual database files.

Together, WAL and checkpoints help PostgreSQL balance durability, recovery, and background storage management.

## 2. Why PostgreSQL?

Considering these requirements, PostgreSQL became a strong candidate for this project.

Its combination of:

- Memory-based caching through shared buffers and the operating system's page cache.
- WAL-based durability and crash recovery.
- B-tree indexing for efficient key lookups.
- Index-only scans when visibility conditions permit.
- Checkpoint-based management of dirty pages and recovery.

made it a suitable choice for the expected read-heavy workload.

Redis also plays an important role in the architecture as an additional caching layer. PostgreSQL remains the primary persistent data store, while Redis helps reduce repeated database lookups for frequently accessed links.

The combination of these components provides a storage architecture designed around fast reads, persistent data, and efficient link resolution.