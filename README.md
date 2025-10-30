# Test FOR UPDATE Behavior

Project ini membuktikan behavior `SELECT ... FOR UPDATE` di PostgreSQL menggunakan GORM.

## 🎯 Tujuan

Membuktikan bahwa:
1. `SELECT FOR UPDATE` melakukan **LOCK FIRST, THEN FETCH**
2. Process yang kedua akan **WAIT** sampai lock released
3. Process yang kedua fetch **FRESH DATA**, bukan stale data
4. Tidak terjadi **DOUBLE PROCESSING**

## 🔧 Setup

### 1. Install Dependencies

```bash
cd test-for-update
go mod download
```

### 2. Setup Database

Database sudah dikonfigurasi:
- Host: localhost
- User: ahmadfadilah
- Password: postgres
- Database: mydb

Table akan dibuat otomatis oleh program.

## 🚀 Run Test

```bash
go run main.go
```

## 📊 Apa yang Terjadi

### Timeline:

```
T=0s:  Process-1 START
       ├─ Execute: SELECT ... FOR UPDATE LIMIT 3
       ├─ Lock ACQUIRED ✅
       ├─ Fetch 3 rows (status=PENDING)
       └─ Start processing (15 seconds)

T=5s:  Process-2 START (Process-1 masih running!)
       ├─ Execute: SELECT ... FOR UPDATE LIMIT 3
       ├─ Try to LOCK same rows
       └─ ⏳ BLOCKED! (Waiting for Process-1)

T=15s: Process-1 FINISH
       ├─ UPDATE status = PROCESSED
       ├─ COMMIT transaction
       └─ 🔓 Release LOCK

T=15s: Process-2 CONTINUE
       ├─ Lock ACQUIRED (after waiting ~10s)
       ├─ Fetch data (FRESH!)
       ├─ Result: 0 rows (status sudah PROCESSED)
       └─ COMMIT (no changes)
```

## 📋 Expected Output

```
🔵 [PROCESS-1] ==================== START ====================
⏰ [PROCESS-1] Started at: 10:15:00.000
🔄 [PROCESS-1] Transaction started
📥 [PROCESS-1] Executing: SELECT * FROM hot_list_transactions WHERE status='PENDING' FOR UPDATE LIMIT 3;
🔒 [PROCESS-1] Trying to LOCK rows...
✅ [PROCESS-1] Lock ACQUIRED in 2ms!
📊 [PROCESS-1] Fetched 3 rows after lock

📋 [PROCESS-1] Data yang di-fetch:
   1. ID=1, AccountID=merchant-A, Amount=10000.00, Status=PENDING
   2. ID=2, AccountID=merchant-A, Amount=20000.00, Status=PENDING
   3. ID=3, AccountID=merchant-A, Amount=15000.00, Status=PENDING

⚙️  [PROCESS-1] Processing data... (will take 15 seconds)
   [PROCESS-1] Still processing... (3/15 seconds)

🟢 [PROCESS-2] ==================== START ====================
⏰ [PROCESS-2] Started at: 10:15:05.000 (Process-1 still running!)
🔄 [PROCESS-2] Transaction started
📥 [PROCESS-2] Executing: SELECT * FROM hot_list_transactions WHERE status='PENDING' FOR UPDATE LIMIT 3;
🔒 [PROCESS-2] Trying to LOCK rows...
⏳ [PROCESS-2] ⚠️  BLOCKED! Waiting for Process-1 to release lock...

   [PROCESS-1] Still processing... (6/15 seconds)
   [PROCESS-1] Still processing... (9/15 seconds)
   [PROCESS-1] Still processing... (12/15 seconds)

💾 [PROCESS-1] Updating status to PROCESSED...
✅ [PROCESS-1] Updated 3 rows to PROCESSED
💾 [PROCESS-1] Committing transaction...
✅ [PROCESS-1] Transaction COMMITTED!
🔓 [PROCESS-1] Locks RELEASED!
⏰ [PROCESS-1] Finished at: 10:15:15.000
🔵 [PROCESS-1] ==================== END ====================

✅ [PROCESS-2] Lock ACQUIRED after waiting 10.002s!
📊 [PROCESS-2] Fetched 0 rows (FRESH DATA after Process-1 committed)

📋 [PROCESS-2] ❌ NO DATA! (Status sudah berubah menjadi PROCESSED)
   [PROCESS-2] ✅ Proof: Data di-fetch SETELAH wait, bukan sebelum wait!
   [PROCESS-2] ✅ Proof: Data yang di-fetch adalah FRESH (status=PROCESSED)

💾 [PROCESS-2] Committing transaction (no changes)...
✅ [PROCESS-2] Transaction COMMITTED!
⏰ [PROCESS-2] Finished at: 10:15:15.005
🟢 [PROCESS-2] ==================== END ====================
```

## ✅ Bukti

1. **Process-2 WAIT ~10 detik** sebelum dapat lock
2. **Process-2 fetch 0 rows** (bukan 3 rows)
3. **Status sudah PROCESSED** saat Process-2 fetch
4. **Tidak ada double processing**

## 🎯 Kesimpulan

`SELECT ... FOR UPDATE` behavior:

- ✅ **LOCK FIRST** → kemudian fetch data
- ✅ **WAIT** jika rows sudah locked
- ✅ **FETCH FRESH DATA** setelah wait
- ❌ **TIDAK** fetch data dulu lalu wait
- ❌ **TIDAK** process stale data

## 🔧 Troubleshooting

### Error: Connection refused

Pastikan PostgreSQL running:
```bash
brew services start postgresql
# atau
sudo systemctl start postgresql
```

### Error: Database does not exist

Create database:
```bash
createdb -U ahmadfadilah mydb
```

### Error: Authentication failed

Update password di `main.go` line 27:
```go
dsn := "host=localhost user=ahmadfadilah password=YOUR_PASSWORD dbname=mydb port=5432 sslmode=disable"
```

## 📚 References

- [PostgreSQL SELECT FOR UPDATE](https://www.postgresql.org/docs/current/sql-select.html#SQL-FOR-UPDATE-SHARE)
- [GORM Raw SQL](https://gorm.io/docs/sql_builder.html)
- [Row-Level Locks](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS)

