package logger

import "github.com/sirupsen/logrus"

// Хелперы для логирования полей

func Username(name string) logrus.Fields {
	return logrus.Fields{"username": name}
}

func Email(email string) logrus.Fields {
	return logrus.Fields{"email": email}
}

func UserID(userID int64) logrus.Fields {
	return logrus.Fields{"user_id": userID}
}

func ID(id int64) logrus.Fields {
	return logrus.Fields{"id": id}
}

func User(userID int64, username, email string) logrus.Fields {
	return logrus.Fields{
		"user_id":  userID,
		"username": username,
		"email":    email,
	}
}

func Account(accountID, userID int64, accountNumber string) logrus.Fields {
	return logrus.Fields{
		"account_id":     accountID,
		"user_id":        userID,
		"account_number": accountNumber,
	}
}

func Credit(accountID, userID int64, amount float64) logrus.Fields {
	return logrus.Fields{
		"account_id": accountID,
		"user_id":    userID,
		"amount":     amount,
	}
}

func Card(cardId, accountID, userID int64, cardLast4 string) logrus.Fields {
	return logrus.Fields{
		"card_id":     cardId,
		"account_id":  accountID,
		"user_id":     userID,
		"card_last_4": cardLast4,
	}
}

func Transaction(fromAccountID, toAccountID int64, amount float64) logrus.Fields {
	return logrus.Fields{
		"from_account_id": fromAccountID,
		"to_account_id":   toAccountID,
		"amount":          amount,
	}
}

func Rate(rate float64) logrus.Fields {
	return logrus.Fields{
		"rate": rate,
	}
}
