package main

import (
	"fmt"
	"time"

	"be-dummy/domains"
	"be-dummy/pkg/config"

	"gorm.io/gorm"
)

func main() {
	// Manually set environment or use default connection
	// For seeding, we can directly connect without .env
	db := config.ConnectDB()

	// Auto migrate tabel sesuai domain
	db.AutoMigrate(
		&domains.User{},
		&domains.Course{},
		&domains.Participants{},
		&domains.Session{},
		&domains.Assignment{},
	)

	seedUsers(db)
	seedCourse(db)
	seedPeserta(db)
	seedSession(db)
	seedTugas(db)

	fmt.Println("✅ All seed data inserted successfully!")
}

// ===== USERS =====
func seedUsers(db *gorm.DB) {
	users := []domains.User{
		{Name: "Admin 1", Role: "Admin"},
		{Name: "Mentor 1", Role: "Mentor"},
		{Name: "Mentor 2", Role: "Mentor"},
		{Name: "Peserta 1", Role: "Peserta"},
		{Name: "Peserta 2", Role: "Peserta"},
		{Name: "Peserta 3", Role: "Peserta"},
		{Name: "Peserta 4", Role: "Peserta"},
		{Name: "Peserta 5", Role: "Peserta"},
		{Name: "Peserta 6", Role: "Peserta"},
		{Name: "Peserta 7", Role: "Peserta"},
		// Tambahan 5 data baru
		{Name: "Admin 2", Role: "Admin"},
		{Name: "Mentor 3", Role: "Mentor"},
		{Name: "Mentor 4", Role: "Mentor"},
		{Name: "Peserta 8", Role: "Peserta"},
		{Name: "Peserta 9", Role: "Peserta"},
	}
	db.Create(&users)
	fmt.Println("✅ Users inserted")
}

// ===== Course =====
func seedCourse(db *gorm.DB) {
	Course := []domains.Course{
		{Name: "Bootcamp Golang", Description: "Belajar Backend dengan Golang", MentorID: 2},
		{Name: "Bootcamp Node.js", Description: "Belajar Backend dengan Node.js", MentorID: 3},
		// Tambahan 5 data baru
		{Name: "Bootcamp Python", Description: "Belajar Backend dengan Python", MentorID: 12},
		{Name: "Bootcamp Java", Description: "Belajar Backend dengan Java", MentorID: 13},
		{Name: "Bootcamp React", Description: "Belajar Frontend dengan React", MentorID: 2},
		{Name: "Bootcamp Vue", Description: "Belajar Frontend dengan Vue.js", MentorID: 3},
		{Name: "Bootcamp DevOps", Description: "Belajar DevOps dan Cloud", MentorID: 12},
	}
	db.Create(&Course)
	fmt.Println("✅ Classes inserted")
}

// ===== PESERTA =====
func seedPeserta(db *gorm.DB) {
	peserta := []domains.Participants{
		{UserID: 4, CourseID: 1},
		{UserID: 5, CourseID: 1},
		{UserID: 6, CourseID: 1},
		{UserID: 7, CourseID: 1},
		{UserID: 8, CourseID: 2},
		{UserID: 9, CourseID: 2},
		{UserID: 10, CourseID: 2},
		// Tambahan 5 data baru (menggunakan user yang berbeda)
		{UserID: 14, CourseID: 3}, // Python class
		{UserID: 15, CourseID: 3},
		{UserID: 7, CourseID: 4},  // Java class (user 7 ikut Course lain)
		{UserID: 8, CourseID: 5},  // React class (user 8 ikut Course lain)
		{UserID: 9, CourseID: 6},  // Vue class (user 9 ikut Course lain)
	}
	db.Create(&peserta)
	fmt.Println("✅ Participants inserted")
}

// ===== SESSION =====
func seedSession(db *gorm.DB) {
	session := []domains.Session{
		{Title: "Intro Golang", CourseID: 1, Date: time.Now(), Description: "Pengenalan Golang"},
		{Title: "Golang OOP", CourseID: 1, Date: time.Now(), Description: "Belajar OOP di Golang"},
		{Title: "Intro Node.js", CourseID: 2, Date: time.Now(), Description: "Pengenalan Node.js"},
		// Tambahan 5 data baru
		{Title: "Python Basics", CourseID: 3, Date: time.Now(), Description: "Dasar-dasar Python"},
		{Title: "Java Fundamentals", CourseID: 4, Date: time.Now(), Description: "Fundamental Java Programming"},
		{Title: "React Components", CourseID: 5, Date: time.Now(), Description: "Belajar React Components"},
		{Title: "Vue Router", CourseID: 6, Date: time.Now(), Description: "Routing dengan Vue.js"},
		{Title: "Docker Basics", CourseID: 7, Date: time.Now(), Description: "Pengenalan Docker"},
	}
	db.Create(&session)
	fmt.Println("✅ Sessions inserted")
}

// ===== TUGAS =====
func seedTugas(db *gorm.DB) {
	Score1 := 90.5
	Score2 := 92.0
	Score3 := 85.5
	Score4 := 95.0
	Score5 := 87.5
	Score6 := 91.0
	Score7 := 89.5
	Score8 := 88.0

	tugas := []domains.Assignment{
		{Title: "Tugas Golang 1", SessionID: 1, ParticipantsID: 1, FilePath: "/files/tugas1.pdf", Score: &Score1},
		{Title: "Tugas Golang 2", SessionID: 2, ParticipantsID: 2, FilePath: "/files/tugas2.pdf", Score: &Score2},
		{Title: "Tugas Node.js 1", SessionID: 3, ParticipantsID: 5, FilePath: "/files/tugas3.pdf", Score: &Score3},
		// Tambahan 5 data baru
		{Title: "Tugas Python 1", SessionID: 4, ParticipantsID: 8, FilePath: "/files/tugas4.pdf", Score: &Score4},
		{Title: "Tugas Java 1", SessionID: 5, ParticipantsID: 10, FilePath: "/files/tugas5.pdf", Score: &Score5},
		{Title: "Tugas React 1", SessionID: 6, ParticipantsID: 11, FilePath: "/files/tugas6.pdf", Score: &Score6},
		{Title: "Tugas Vue 1", SessionID: 7, ParticipantsID: 12, FilePath: "/files/tugas7.pdf", Score: &Score7},
		{Title: "Tugas Docker 1", SessionID: 8, ParticipantsID: 9, FilePath: "/files/tugas8.pdf", Score: &Score8},
	}
	db.Create(&tugas)
	fmt.Println("✅ Tasks inserted")
}
