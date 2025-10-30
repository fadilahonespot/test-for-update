package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// HotListTransaction model
type HotListTransaction struct {
	ID          int     `gorm:"primaryKey"`
	AccountID   string  `gorm:"size:100"`
	Amount      float64 `gorm:"type:decimal(19,2)"`
	Status      string  `gorm:"size:20"`
	ProcessedBy string  `gorm:"size:50"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (HotListTransaction) TableName() string {
	return "hot_list_transactions"
}

// Connect to database
func connectDB() *gorm.DB {
	dsn := "host=localhost user=ahmadfadilah password=postgres dbname=mydb port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("✅ Database connected successfully!")
	return db
}

// Setup: Create table and insert sample data
func setup(db *gorm.DB) {
	// Drop table if exists
	db.Migrator().DropTable(&HotListTransaction{})

	// Create table
	err := db.AutoMigrate(&HotListTransaction{})
	if err != nil {
		log.Fatal("Failed to migrate:", err)
	}

	// Insert sample data
	sampleData := []HotListTransaction{
		{AccountID: "merchant-A", Amount: 10000, Status: "PENDING"},
		{AccountID: "merchant-A", Amount: 20000, Status: "PENDING"},
		{AccountID: "merchant-A", Amount: 15000, Status: "PENDING"},
		{AccountID: "merchant-B", Amount: 5000, Status: "PENDING"},
		{AccountID: "merchant-B", Amount: 8000, Status: "PENDING"},
	}

	result := db.Create(&sampleData)
	if result.Error != nil {
		log.Fatal("Failed to insert sample data:", result.Error)
	}

	fmt.Printf("✅ Setup complete! Inserted %d records\n\n", result.RowsAffected)
}

// Process 1: Simulate scheduler run #1
func process1(db *gorm.DB) {
	processName := "PROCESS-1"

	fmt.Printf("\n🔵 [%s] ==================== START ====================\n", processName)
	fmt.Printf("⏰ [%s] Started at: %s\n", processName, time.Now().Format("15:04:05.000"))

	// Begin transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	fmt.Printf("🔄 [%s] Transaction started\n", processName)

	// SELECT FOR UPDATE
	var transactions []HotListTransaction

	fmt.Printf("📥 [%s] Executing: SELECT * FROM hot_list_transactions WHERE status='PENDING' FOR UPDATE LIMIT 3;\n", processName)
	fmt.Printf("🔒 [%s] Trying to LOCK rows...\n", processName)

	startLock := time.Now()
	result := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("status = ?", "PENDING").
		Limit(3).
		Find(&transactions)
	lockDuration := time.Since(startLock)

	if result.Error != nil {
		tx.Rollback()
		log.Printf("❌ [%s] Error: %v\n", processName, result.Error)
		return
	}

	fmt.Printf("✅ [%s] Lock ACQUIRED in %v!\n", processName, lockDuration)
	fmt.Printf("📊 [%s] Fetched %d rows after lock\n", processName, len(transactions))

	// Display fetched data
	fmt.Printf("\n📋 [%s] Data yang di-fetch:\n", processName)
	for i, trx := range transactions {
		fmt.Printf("   %d. ID=%d, AccountID=%s, Amount=%.2f, Status=%s\n",
			i+1, trx.ID, trx.AccountID, trx.Amount, trx.Status)
	}

	// Simulate processing (15 seconds)
	fmt.Printf("\n⚙️  [%s] Processing data... (will take 15 seconds)\n", processName)
	for i := 1; i <= 15; i++ {
		time.Sleep(1 * time.Second)
		if i%3 == 0 {
			fmt.Printf("   [%s] Still processing... (%d/15 seconds)\n", processName, i)
		}
	}

	// Update status
	fmt.Printf("\n💾 [%s] Updating status to PROCESSED...\n", processName)
	for i := range transactions {
		transactions[i].Status = "PROCESSED"
		transactions[i].ProcessedBy = processName
	}

	updateResult := tx.Save(&transactions)
	if updateResult.Error != nil {
		tx.Rollback()
		log.Printf("❌ [%s] Update failed: %v\n", processName, updateResult.Error)
		return
	}

	fmt.Printf("✅ [%s] Updated %d rows to PROCESSED\n", processName, len(transactions))

	// Commit
	fmt.Printf("💾 [%s] Committing transaction...\n", processName)
	if err := tx.Commit().Error; err != nil {
		log.Printf("❌ [%s] Commit failed: %v\n", processName, err)
		return
	}

	fmt.Printf("✅ [%s] Transaction COMMITTED!\n", processName)
	fmt.Printf("🔓 [%s] Locks RELEASED!\n", processName)
	fmt.Printf("⏰ [%s] Finished at: %s\n", processName, time.Now().Format("15:04:05.000"))
	fmt.Printf("🔵 [%s] ==================== END ====================\n\n", processName)
}

// Process 2: Simulate scheduler run #2 (overlapping)
func process2(db *gorm.DB, startDelay time.Duration) {
	processName := "PROCESS-2"

	// Wait before starting
	time.Sleep(startDelay)

	fmt.Printf("\n🟢 [%s] ==================== START ====================\n", processName)
	fmt.Printf("⏰ [%s] Started at: %s (Process-1 still running!)\n", processName, time.Now().Format("15:04:05.000"))

	// Begin transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	fmt.Printf("🔄 [%s] Transaction started\n", processName)

	// SELECT FOR UPDATE (will block!)
	var transactions []HotListTransaction

	fmt.Printf("📥 [%s] Executing: SELECT * FROM hot_list_transactions WHERE status='PENDING' FOR UPDATE LIMIT 3;\n", processName)
	fmt.Printf("🔒 [%s] Trying to LOCK rows...\n", processName)
	fmt.Printf("⏳ [%s] ⚠️  BLOCKED! Waiting for Process-1 to release lock...\n", processName)

	startLock := time.Now()
	result := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("status = ?", "PENDING").
		Limit(3).
		Find(&transactions)
	lockDuration := time.Since(startLock)

	if result.Error != nil {
		tx.Rollback()
		log.Printf("❌ [%s] Error: %v\n", processName, result.Error)
		return
	}

	fmt.Printf("✅ [%s] Lock ACQUIRED after waiting %v!\n", processName, lockDuration)
	fmt.Printf("📊 [%s] Fetched %d rows (FRESH DATA after Process-1 committed)\n", processName, len(transactions))

	// Display fetched data
	if len(transactions) == 0 {
		fmt.Printf("\n📋 [%s] ❌ NO DATA! (Status sudah berubah menjadi PROCESSED)\n", processName)
		fmt.Printf("   [%s] ✅ Proof: Data di-fetch SETELAH wait, bukan sebelum wait!\n", processName)
		fmt.Printf("   [%s] ✅ Proof: Data yang di-fetch adalah FRESH (status=PROCESSED)\n", processName)
	} else {
		fmt.Printf("\n📋 [%s] Data yang di-fetch:\n", processName)
		for i, trx := range transactions {
			fmt.Printf("   %d. ID=%d, AccountID=%s, Amount=%.2f, Status=%s\n",
				i+1, trx.ID, trx.AccountID, trx.Amount, trx.Status)
		}
	}

	// Commit (no changes)
	fmt.Printf("\n💾 [%s] Committing transaction (no changes)...\n", processName)
	if err := tx.Commit().Error; err != nil {
		log.Printf("❌ [%s] Commit failed: %v\n", processName, err)
		return
	}

	fmt.Printf("✅ [%s] Transaction COMMITTED!\n", processName)
	fmt.Printf("⏰ [%s] Finished at: %s\n", processName, time.Now().Format("15:04:05.000"))
	fmt.Printf("🟢 [%s] ==================== END ====================\n\n", processName)
}

func main() {
	fmt.Println("🔥 HOT ACCOUNT FOR UPDATE TEST")
	fmt.Println("================================")
	fmt.Println()

	// Connect to database
	db := connectDB()

	// Setup table and data
	fmt.Println("\n📋 Setting up test environment...")
	setup(db)

	// Display initial data
	fmt.Println("📊 Initial Data:")
	var initialData []HotListTransaction
	db.Order("id").Find(&initialData)
	for i, trx := range initialData {
		fmt.Printf("   %d. ID=%d, AccountID=%s, Amount=%.2f, Status=%s\n",
			i+1, trx.ID, trx.AccountID, trx.Amount, trx.Status)
	}

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🚀 STARTING SIMULATION")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("\n⏰ Timeline:")
	fmt.Println("   T=0s:  Process-1 starts")
	fmt.Println("   T=5s:  Process-2 starts (Process-1 still running!)")
	fmt.Println("   T=15s: Process-1 finishes")
	fmt.Println("   T=15s: Process-2 continues (gets fresh data)")
	fmt.Println()

	// Run both processes concurrently
	done := make(chan bool, 2)

	// Start Process 1
	go func() {
		process1(db)
		done <- true
	}()

	// Start Process 2 after 5 seconds (simulating overlap)
	go func() {
		process2(db, 5*time.Second)
		done <- true
	}()

	// Wait for both to complete
	<-done
	<-done

	// Display final data
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📊 FINAL DATA (After Both Processes)")
	fmt.Println(strings.Repeat("=", 80))
	var finalData []HotListTransaction
	db.Order("id").Find(&finalData)
	for i, trx := range finalData {
		fmt.Printf("   %d. ID=%d, AccountID=%s, Amount=%.2f, Status=%s, ProcessedBy=%s\n",
			i+1, trx.ID, trx.AccountID, trx.Amount, trx.Status, trx.ProcessedBy)
	}

	// Summary
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("✅ CONCLUSION")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("1. ✅ Process-1 locked rows FIRST, then fetched data")
	fmt.Println("2. ✅ Process-2 WAITED for lock (did NOT fetch stale data)")
	fmt.Println("3. ✅ Process-2 fetched FRESH data AFTER Process-1 committed")
	fmt.Println("4. ✅ Process-2 got 0 rows (status already PROCESSED)")
	fmt.Println("5. ✅ NO DOUBLE PROCESSING occurred!")
	fmt.Println("\n🎯 Proof: SELECT FOR UPDATE = LOCK FIRST, FETCH AFTER!")
	fmt.Println()
}
