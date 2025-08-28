func AddBalance(c *gin.Context) {
    var req struct {
        Amount int `json:"amount"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }

    userID, _ := c.Get("userID")
    var balance models.Balance
    database.DB.Where("user_id = ?", userID).First(&balance)

    balance.Amount += req.Amount

    level := 1
    if balance.Amount > 3000000 {
        level = 4
    } else if balance.Amount > 2000000 {
        level = 3
    } else if balance.Amount > 1000000 {
        level = 2
    }
    database.DB.Model(&models.User{}).Where("id = ?", userID).Update("level", level)

    database.DB.Save(&balance)

    c.JSON(http.StatusOK, balance)
}
