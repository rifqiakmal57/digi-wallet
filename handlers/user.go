func ListUsers(c *gin.Context) {
    var users []models.User
    sortOrder := c.Query("sort_amount")

    query := database.DB.Preload("Balance")
    if sortOrder == "asc" {
        query = query.Order("balance.amount ASC")
    } else if sortOrder == "desc" {
        query = query.Order("balance.amount DESC")
    }

    if err := query.Find(&users).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, users)
}

type User struct {
    gorm.Model
    Username string `gorm:"unique"`
    Password string
    Level    int    `gorm:"default:1;not null"`
    Balance  Balance
}
