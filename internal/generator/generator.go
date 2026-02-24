package generator

import (
	"encoding/json"
	"os"
	"math/rand"
	"path/filepath"
	"time"

	"dasm-honeypot/pkg/models"
)

var dbNames []string
var tableNames []string
var columnNames []string
var mutationCounter int

func init() {
	rand.Seed(time.Now().UnixNano())
	loadDatabaseNames()
	mutationCounter = 0
}

func loadDatabaseNames() {
	// Try multiple paths
	paths := []string{
		filepath.Join("data", "database_names.json"),
		filepath.Join("/app", "data", "database_names.json"),
		"database_names.json",
	}
	
	var data []byte
	var err error
	for _, path := range paths {
		data, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	
	if err != nil {
		// Fallback to default names
		dbNames = getDefaultDatabaseNames()
		tableNames = getDefaultTableNames()
		columnNames = getDefaultColumnNames()
		return
	}

	var dataStruct struct {
		DatabaseNames struct {
			ProductionLike      []string `json:"production_like"`
			AlluringSubtle      []string `json:"alluring_subtle"`
			HiddenGems          []string `json:"hidden_gems"`
			EnticingButRealistic []string `json:"enticing_but_realistic"`
		} `json:"database_names"`
		TableNames struct {
			Users     []string `json:"users"`
			Sensitive []string `json:"sensitive"`
			Admin     []string `json:"admin"`
			Common    []string `json:"common"`
		} `json:"table_names"`
		ColumnNames struct {
			Authentication []string `json:"authentication"`
			Personal       []string `json:"personal"`
			Admin          []string `json:"admin"`
		} `json:"column_names"`
	}

	if err := json.Unmarshal(data, &dataStruct); err == nil {
		// Combine all database name categories
		dbNames = append(dbNames, dataStruct.DatabaseNames.ProductionLike...)
		dbNames = append(dbNames, dataStruct.DatabaseNames.AlluringSubtle...)
		dbNames = append(dbNames, dataStruct.DatabaseNames.HiddenGems...)
		dbNames = append(dbNames, dataStruct.DatabaseNames.EnticingButRealistic...)
		
		// Combine table names
		tableNames = append(tableNames, dataStruct.TableNames.Users...)
		tableNames = append(tableNames, dataStruct.TableNames.Sensitive...)
		tableNames = append(tableNames, dataStruct.TableNames.Admin...)
		tableNames = append(tableNames, dataStruct.TableNames.Common...)
		
		// Combine column names
		columnNames = append(columnNames, dataStruct.ColumnNames.Authentication...)
		columnNames = append(columnNames, dataStruct.ColumnNames.Personal...)
		columnNames = append(columnNames, dataStruct.ColumnNames.Admin...)
	} else {
		dbNames = getDefaultDatabaseNames()
		tableNames = getDefaultTableNames()
		columnNames = getDefaultColumnNames()
	}
}

func GenerateDatabaseResponse(attackType string, depth int) models.DatabaseResponse {
	mutationCounter++
	
	// Select database name (mutate based on counter)
	dbIndex := (mutationCounter + depth) % len(dbNames)
	if dbIndex < 0 || dbIndex >= len(dbNames) {
		dbIndex = 0
	}
	
	dbName := dbNames[dbIndex]
	
	// Generate tables based on attack type and depth
	tables := generateTables(attackType, depth)
	
	// Generate fake rows if depth is sufficient
	var rows []interface{}
	if depth > 2 {
		rows = generateFakeRows(depth)
	}
	
	response := models.DatabaseResponse{
		Database: dbName,
		Tables:   tables,
		Rows:     rows,
		Message:  generateMessage(depth),
	}
	
	return response
}

func generateTables(attackType string, depth int) []models.TableInfo {
	numTables := 3 + (depth % 5) // 3-7 tables
	
	tables := make([]models.TableInfo, 0, numTables)
	usedNames := make(map[string]bool)
	
	for i := 0; i < numTables && len(tables) < numTables; i++ {
		tableName := tableNames[rand.Intn(len(tableNames))]
		if usedNames[tableName] {
			tableName = tableName + "_" + string(rune(48+i))
		}
		usedNames[tableName] = true
		
		numCols := 3 + (depth % 4) // 3-6 columns
		cols := make([]string, 0, numCols)
		usedCols := make(map[string]bool)
		
		for j := 0; j < numCols; j++ {
			colName := columnNames[rand.Intn(len(columnNames))]
			if usedCols[colName] {
				colName = colName + "_" + string(rune(48+j))
			}
			usedCols[colName] = true
			cols = append(cols, colName)
		}
		
		rowCount := 10 + (depth * 5) + rand.Intn(100)
		
		tables = append(tables, models.TableInfo{
			Name:     tableName,
			Columns:  cols,
			RowCount: rowCount,
		})
	}
	
	return tables
}

func generateFakeRows(depth int) []interface{} {
	numRows := 5 + (depth % 10)
	rows := make([]interface{}, 0, numRows)
	
	for i := 0; i < numRows; i++ {
		row := map[string]interface{}{
			"id":       1000 + i + (depth * 100),
			"username": generateFakeUsername(i),
			"email":    generateFakeEmail(i),
			"created":  time.Now().AddDate(0, 0, -rand.Intn(365)).Format(time.RFC3339),
		}
		rows = append(rows, row)
	}
	
	return rows
}

func generateFakeUsername(index int) string {
	names := []string{"admin", "user", "test", "demo", "guest", "service", "api", "system"}
	return names[index%len(names)] + string(rune(48+index))
}

func generateFakeEmail(index int) string {
	return generateFakeUsername(index) + "@example.com"
}

func generateMessage(depth int) string {
	messages := []string{
		"Query executed successfully",
		"Found matching records",
		"Database connection established",
		"Retrieving data...",
		"Processing request...",
	}
	
	if depth > 5 {
		return "Large result set detected. Use LIMIT for better performance."
	}
	
	return messages[depth%len(messages)]
}

func getDefaultDatabaseNames() []string {
	return []string{
		"prod_customer_data",
		"internal_billing_v2",
		"legacy_user_db",
		"staging_payment_gateway",
		"corp_financial_2024",
		"partner_integration_db",
		"compliance_audit_logs",
		"api_credentials_store",
		"_temp_admin_access",
		"dev_secret_keys",
	}
}

func getDefaultTableNames() []string {
	return []string{
		"users",
		"user_accounts",
		"user_credentials",
		"passwords",
		"admin_users",
		"products",
		"orders",
		"transactions",
	}
}

func getDefaultColumnNames() []string {
	return []string{
		"id",
		"username",
		"password",
		"email",
		"user_id",
		"first_name",
		"last_name",
		"created_at",
	}
}
