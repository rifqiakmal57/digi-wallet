func DeleteUser(c *gin.Context) {
    targetID := c.Param("id")
    userID, _ := c.Get("userID")

    var currentUser, targetUser models.User
    database.DB.First(&currentUser, userID)
    database.DB.First(&targetUser, targetID)

    if currentUser.Level <= targetUser.Level {
        c.JSON(http.StatusForbidden, gin.H{"error": "cannot delete user with equal or higher level"})
        return
    }

    database.DB.Delete(&targetUser)
    c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}
