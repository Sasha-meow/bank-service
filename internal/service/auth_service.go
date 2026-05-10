package service

import (
	"bank-service/internal/constant"
	"bank-service/internal/logger"
	"bank-service/internal/model"
	"bank-service/internal/repository"
	"bank-service/internal/util"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo            *repository.UserRepository
	jwtManager          *util.JWTManager
	notificationService *NotificationService
}

func NewAuthService(userRepo *repository.UserRepository, jwtManager *util.JWTManager, notificationService *NotificationService) *AuthService {
	return &AuthService{
		userRepo:            userRepo,
		jwtManager:          jwtManager,
		notificationService: notificationService,
	}
}

// Register регистрирует нового пользователя и отправляет приветственное сообщение
func (authService *AuthService) Register(request *model.RegisterRequest) (*model.User, error) {
	adminExists, err := authService.userRepo.ExistsAdmin()
	if err != nil {
		return nil, logger.ErrorTechnical(err, "failed to check admin existence", nil)
	}

	// Если админа нет - присваивает роль админа
	role := constant.RoleUser
	if !adminExists {
		role = constant.RoleAdmin
	}

	exists, err := authService.userRepo.ExistsByUsername(request.Username)
	if err != nil {
		return nil, logger.ErrorTechnical(err, "failed to check username", logger.Username(request.Username))
	}
	if exists {
		return nil, logger.ErrorBusiness("username already exists", logger.Username(request.Username))
	}

	emailExists, err := authService.userRepo.ExistsByEmail(request.Email)
	if err != nil {
		return nil, logger.ErrorTechnical(err, "failed to check email", logger.Email(request.Email))
	}
	if emailExists {
		return nil, logger.ErrorBusiness("email already exists", logger.Email(request.Email))
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, logger.ErrorTechnical(err, "could not hash password", nil)
	}

	user := &model.User{
		Username:     request.Username,
		Email:        request.Email,
		PasswordHash: string(hashedPassword),
		Role:         role,
	}

	if err := authService.userRepo.Create(user); err != nil {
		return nil, logger.ErrorTechnical(err, logger.FailedToCreateMsg(constant.User), logger.User(user.ID, user.Username, user.Email))
	}

	go func() {
		_ = authService.notificationService.SendWelcomeNotification(user)
	}()

	logger.Info(logger.SuccessCreateMsg(constant.User), logger.User(user.ID, user.Username, user.Email))

	return user, nil
}

// Login аутентифицирует пользователя по логну и паролю
func (authService *AuthService) Login(request *model.LoginRequest) (string, *model.User, error) {
	user, err := authService.userRepo.GetByUsername(request.Username)
	if err != nil {
		return "", nil, logger.ErrorTechnical(err, "failed to get user by username", logger.Username(request.Username))
	}
	if user == nil {
		return "", nil, logger.ErrorBusiness(logger.NotFoundMsg(constant.User), logger.Username(request.Username))
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		return "", nil, logger.ErrorBusiness("invalid password", logger.Username(request.Username))
	}

	token, err := authService.jwtManager.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return "", nil, logger.ErrorTechnical(err, "failed to generate token", nil)
	}

	logger.Info("user successfully login", logger.User(user.ID, user.Username, user.Email))

	return token, user, nil
}
