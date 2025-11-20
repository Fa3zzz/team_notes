package database

func DatabseUsertoLogedInUser(user User) User {
	return User{
		ID:       user.ID,
		Username: user.Username,
		ApiKey:   user.ApiKey,
	}
}
