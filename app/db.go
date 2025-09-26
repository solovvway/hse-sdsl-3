package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	// _ "github.com/lib/pq"

	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

type positions struct {
	PositionID uint   `gorm:"primaryKey" json:"PositionID"`
	Position   string `json:"Position"`
}

type office struct {
	OfficeID uint   `gorm:"primaryKey" json:"OfficeID"`
	Country  string `json:"Country"`
}

type employees struct {
	EmployeeID uint   `gorm:"primaryKey" json:"EmployeeID"`
	OfficeID   uint   `json:"OfficeID"`
	PositionID uint   `json:"PositionID"`
	FirstName  string `json:"FirstName"`
	LastName   string `json:"LastName"`
	HireDate   string `json:"HireDate"`
}

type salary struct {
	EmployeeID uint `gorm:"primaryKey" json:"EmployeeID"`
	Salary     int  `json:"Salary"`
}

type UpdateRequest struct {
	Table  string            `json:"table"`
	Where  map[string]string `json:"where"`
	Assign map[string]string `json:"assign"`
}
type InsertRequest struct {
	Table  string                 `json:"table"`
	Values map[string]interface{} `json:"values"`
	Linked []LinkedInsert         `json:"linked,omitempty"`
}

type LinkedInsert struct {
	Table      string                 `json:"table"`
	Values     map[string]interface{} `json:"values"`
	ForeignKey string                 `json:"foreign_key"`
	RefTable   string                 `json:"ref_table"`
	RefField   string                 `json:"ref_field"`
}

func InitDB(c Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=5432 sslmode=disable",
		c.DB.POSTGRES_HOST,
		c.DB.POSTGRES_USERNAME,
		c.DB.POSTGRES_PASSWORD,
		c.DB.POSTGRES_DB,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
func ShowTableHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		table := r.URL.Query().Get("table")
		if table == "" {
			http.Error(w, "missing table parameter", http.StatusBadRequest)
			return
		}

		all_params := r.URL.Query()
		delete(all_params, "table")

		var results []map[string]interface{}

		dbQuery := db.Table(table)

		if len(all_params) > 0 {
			filters := map[string]interface{}{}
			for key, values := range all_params {
				if len(values) > 0 {
					filters[key] = values[0]
				}
			}
			dbQuery = dbQuery.Where(filters)
		}

		if err := dbQuery.Find(&results).Error; err != nil {
			http.Error(w, fmt.Sprintf("error querying table: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(results); err != nil {
			http.Error(w, fmt.Sprintf("json encode error: %v", err), http.StatusInternalServerError)
		}

	}
}

func UpdateTableHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req UpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("json decode error: %v", err), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		dbQuery := db.Table(req.Table)

		if len(req.Where) > 0 {
			filters := make(map[string]interface{})
			for key, value := range req.Where {
				filters[key] = value
			}
			dbQuery = dbQuery.Where(filters)
		}

		if len(req.Assign) > 0 {
			updates := make(map[string]interface{})
			for key, value := range req.Assign {
				updates[key] = value
			}
			if err := dbQuery.Updates(updates).Error; err != nil {
				http.Error(w, fmt.Sprintf("database update error: %v", err), http.StatusInternalServerError)
				return
			}
		}

		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{"status": "success", "message": "Table updated successfully"}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, fmt.Sprintf("json encode error: %v", err), http.StatusInternalServerError)
			return
		}
	}
}

func InsertTableHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req InsertRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("json decode error: %v", err), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Insert into primary table
		result := db.Table(req.Table).Create(req.Values)
		if result.Error != nil {
			http.Error(w, fmt.Sprintf("insert error: %v", result.Error), http.StatusInternalServerError)
			return
		}

		// // Get the inserted ID (assuming 'id' is the primary key)
		// var insertedID interface{}
		// if err := db.Table(req.Table).Select("id").Where(req.Values).Scan(&insertedID).Error; err != nil {
		// 	http.Error(w, fmt.Sprintf("fetch id error: %v", err), http.StatusInternalServerError)
		// 	return
		// }

		// // Insert into linked tables
		// for _, linked := range req.Linked {
		// 	linked.Values[linked.ForeignKey] = insertedID
		// 	if err := db.Table(linked.Table).Create(linked.Values).Error; err != nil {
		// 		http.Error(w, fmt.Sprintf("linked insert error: %v", err), http.StatusInternalServerError)
		// 		return
		// 	}
		// }

		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"status": "success",
			// "id":     insertedID,
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, fmt.Sprintf("json encode error: %v", err), http.StatusInternalServerError)
		}
	}
}
