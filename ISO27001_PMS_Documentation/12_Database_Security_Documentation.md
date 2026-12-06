# Database security documentation

Database access uses configured environment values and GORM operations. Models use UUIDs, indexes, foreign-key relationships and transactions. Local test setup previously used configured database state; the workflow fixture is now deterministic, while a dedicated test database remains an operational recommendation.
