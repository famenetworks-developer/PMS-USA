# Database architecture and ERD

PostgreSQL is accessed through GORM and migrated from the model list in `backend/internal/database/database.go`. Core relationships include Hotel to Property, Property to Floor/Room/RoomType, Guest to Reservation, Reservation to Folio/Invoice, and User to AuditLog. The database is transactional; production privileges and backup evidence require confirmation.
