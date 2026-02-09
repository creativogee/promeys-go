package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	idgen "github.com/promeys/promeys-go/internal/platform/id"
)

const (
	rootEmail    = "root@promeys.com"
	rootPassword = "Root@Promeys2024!"
	rootRoleName = "Root"
)

type permission struct {
	resource    string
	action      string
	description string
}

func main() {
	// Load .env file
	_ = godotenv.Load()

	// Build DSN
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_NAME", "promeys"),
		getEnv("DB_SSL_MODE", "disable"),
	)

	// Connect to database
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	fmt.Println("Database connected. Starting seed...")

	if err := seedRootUser(ctx, db); err != nil {
		log.Fatalf("Failed to seed root user: %v", err)
	}

	fmt.Println("Seeder finished.")
}

func seedRootUser(ctx context.Context, db *sql.DB) error {
	// Start transaction
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Check if root admin already exists
	var existingID string
	err = tx.QueryRowContext(ctx, "SELECT id FROM admin WHERE email = $1", rootEmail).Scan(&existingID)
	if err == nil {
		fmt.Println("Root admin already exists. Skipping seed.")
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("check existing admin: %w", err)
	}

	// Create root admin user
	// Password is hashed by the database trigger trg_admin_hash_password
	rootAdminID := idgen.New()
	firstName := "Root"
	lastName := "Admin"

	fmt.Println("Creating root admin user...")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO admin (id, email, password, first_name, last_name, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
	`, rootAdminID, rootEmail, rootPassword, firstName, lastName, true)
	if err != nil {
		return fmt.Errorf("insert admin: %w", err)
	}

	// Check if role exists or create
	var finalRoleID string
	err = tx.QueryRowContext(ctx, "SELECT id FROM role WHERE name = $1", rootRoleName).Scan(&finalRoleID)
	if err == sql.ErrNoRows {
		// Create new role
		finalRoleID = idgen.New()
		fmt.Println("Creating Root role...")
		_, err = tx.ExecContext(ctx, `
			INSERT INTO role (id, name, description, created_at, updated_at)
			VALUES ($1, $2, $3, NOW(), NOW())
		`, finalRoleID, rootRoleName, "Root administrator with permissions to manage admins, roles, and permissions")
		if err != nil {
			return fmt.Errorf("insert role: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("check existing role: %w", err)
	} else {
		fmt.Println("Root role already exists, using existing role ID")
	}

	// Define all possible permissions (used across admin, banking, and operations routes)
	permissions := []permission{
		// System-wide full access
		{resource: "*", action: "*", description: "Full system access - all resources and actions"},
		// Admin
		{resource: "admin", action: "create", description: "Create admin users"},
		{resource: "admin", action: "get", description: "View admin users"},
		{resource: "admin", action: "list", description: "List admin users"},
		{resource: "admin", action: "update", description: "Update admin users"},
		{resource: "admin", action: "delete", description: "Delete admin users"},
		{resource: "admin", action: "*", description: "All admin management operations"},
		// Role
		{resource: "role", action: "create", description: "Create roles"},
		{resource: "role", action: "get", description: "View roles"},
		{resource: "role", action: "list", description: "List roles"},
		{resource: "role", action: "update", description: "Update roles"},
		{resource: "role", action: "delete", description: "Delete roles"},
		{resource: "role", action: "*", description: "All role management operations"},
		// Permission
		{resource: "permission", action: "create", description: "Create permissions"},
		{resource: "permission", action: "get", description: "View permissions"},
		{resource: "permission", action: "list", description: "List permissions"},
		{resource: "permission", action: "update", description: "Update permissions"},
		{resource: "permission", action: "delete", description: "Delete permissions"},
		{resource: "permission", action: "*", description: "All permission management operations"},
		// Finance (fee configs, plans, reports)
		{resource: "finance", action: "create", description: "Create finance configs (fee configs, plans)"},
		{resource: "finance", action: "get", description: "View finance data"},
		{resource: "finance", action: "list", description: "List finance configs"},
		{resource: "finance", action: "update", description: "Update finance configs"},
		{resource: "finance", action: "delete", description: "Delete finance configs"},
		{resource: "finance", action: "*", description: "All finance operations (fee configs, plans, reports)"},
		// Audit
		{resource: "audit", action: "get", description: "View audit logs"},
		{resource: "audit", action: "list", description: "List audit logs"},
		{resource: "audit", action: "*", description: "All audit operations"},
		// Ledger
		{resource: "ledger", action: "get", description: "View ledger entries"},
		{resource: "ledger", action: "list", description: "List ledger entries"},
		{resource: "ledger", action: "*", description: "All ledger operations"},
		// Journal
		{resource: "journal", action: "get", description: "View journal entries"},
		{resource: "journal", action: "list", description: "List journal entries"},
		{resource: "journal", action: "*", description: "All journal operations"},
		// Posting
		{resource: "posting", action: "create", description: "Create posting rules"},
		{resource: "posting", action: "get", description: "View posting rules"},
		{resource: "posting", action: "list", description: "List posting rules"},
		{resource: "posting", action: "update", description: "Update posting rules"},
		{resource: "posting", action: "*", description: "All posting operations"},
		// Reconciliation
		{resource: "reconciliation", action: "create", description: "Create reconciliation records"},
		{resource: "reconciliation", action: "get", description: "View reconciliation records"},
		{resource: "reconciliation", action: "list", description: "List reconciliation records"},
		{resource: "reconciliation", action: "update", description: "Update reconciliation records"},
		{resource: "reconciliation", action: "*", description: "All reconciliation operations"},
		// Lien
		{resource: "lien", action: "create", description: "Create liens"},
		{resource: "lien", action: "get", description: "View liens"},
		{resource: "lien", action: "list", description: "List liens"},
		{resource: "lien", action: "update", description: "Update liens"},
		{resource: "lien", action: "*", description: "All lien operations"},
		// Polygon (approvals, verification, pricing)
		{resource: "polygon", action: "create", description: "Create polygon configs"},
		{resource: "polygon", action: "get", description: "View polygon data"},
		{resource: "polygon", action: "list", description: "List polygon records"},
		{resource: "polygon", action: "update", description: "Update polygon records"},
		{resource: "polygon", action: "delete", description: "Delete/deactivate polygon configs"},
		{resource: "polygon", action: "*", description: "All polygon operations"},
		// Points
		{resource: "points", action: "create", description: "Create points configs"},
		{resource: "points", action: "get", description: "View points data"},
		{resource: "points", action: "list", description: "List points records"},
		{resource: "points", action: "update", description: "Update points (adjust)"},
		{resource: "points", action: "*", description: "All points operations"},
		// Sponsor
		{resource: "sponsor", action: "create", description: "Create sponsor accounts"},
		{resource: "sponsor", action: "get", description: "View sponsor accounts"},
		{resource: "sponsor", action: "list", description: "List sponsor accounts"},
		{resource: "sponsor", action: "update", description: "Update sponsor accounts"},
		{resource: "sponsor", action: "*", description: "All sponsor operations"},
		// Exchange
		{resource: "exchange", action: "create", description: "Create exchange rates"},
		{resource: "exchange", action: "get", description: "View exchange rates"},
		{resource: "exchange", action: "list", description: "List exchange rates"},
		{resource: "exchange", action: "update", description: "Update exchange rates"},
		{resource: "exchange", action: "delete", description: "Delete exchange rates"},
		{resource: "exchange", action: "*", description: "All exchange operations"},
		// Account (chart of accounts)
		{resource: "account", action: "create", description: "Create GL accounts"},
		{resource: "account", action: "update", description: "Update GL accounts"},
		{resource: "account", action: "delete", description: "Delete GL accounts"},
		{resource: "account", action: "*", description: "All account (GL) operations"},
		// Customer
		{resource: "customer", action: "get", description: "View customers"},
		{resource: "customer", action: "list", description: "List customers"},
		{resource: "customer", action: "*", description: "All customer operations"},
		// Business
		{resource: "business", action: "get", description: "View businesses"},
		{resource: "business", action: "list", description: "List businesses"},
		{resource: "business", action: "*", description: "All business operations"},
	}

	fmt.Println("Creating permissions...")
	permissionIDs := make([]string, 0, len(permissions))

	for _, perm := range permissions {
		permName := fmt.Sprintf("%s:%s", perm.resource, perm.action)

		var permID string
		err = tx.QueryRowContext(ctx, "SELECT id FROM permission WHERE name = $1", permName).Scan(&permID)
		if err == sql.ErrNoRows {
			// Create new permission
			permID = idgen.New()
			_, err = tx.ExecContext(ctx, `
				INSERT INTO permission (id, name, resource, action, description, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
			`, permID, permName, perm.resource, perm.action, perm.description)
			if err != nil {
				return fmt.Errorf("insert permission %s: %w", permName, err)
			}
		} else if err != nil {
			return fmt.Errorf("check existing permission %s: %w", permName, err)
		}
		permissionIDs = append(permissionIDs, permID)
	}

	// Link permissions to role
	fmt.Println("Linking permissions to Root role...")
	for _, permID := range permissionIDs {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO role_permission (role_id, permission_id, created_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (role_id, permission_id) DO NOTHING
		`, finalRoleID, permID)
		if err != nil {
			return fmt.Errorf("link permission %s to role: %w", permID, err)
		}
	}

	// Link admin to role
	fmt.Println("Linking root admin to Root role...")
	_, err = tx.ExecContext(ctx, `
		INSERT INTO admin_role (admin_id, role_id, created_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (admin_id, role_id) DO NOTHING
	`, rootAdminID, finalRoleID)
	if err != nil {
		return fmt.Errorf("link admin to role: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	fmt.Println("Root user seed completed successfully!")
	fmt.Printf("   Email: %s\n", rootEmail)
	fmt.Printf("   Password: %s\n", rootPassword)
	fmt.Printf("   Admin ID: %s\n", rootAdminID)
	fmt.Printf("   Role ID: %s\n", finalRoleID)

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
