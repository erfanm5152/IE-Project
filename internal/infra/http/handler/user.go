package handler

import (
	"errors"
	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"project/internal/domain/model"
	"project/internal/domain/repository/user"
	"project/internal/infra/http/request"
	"strconv"
	"time"
)

type User struct {
	repo   user.Repository
	jwtKey []byte
}

func NewUser(repo user.Repository, jwtKey []byte) *User {
	return &User{
		repo:   repo,
		jwtKey: jwtKey,
	}
}
func (u *User) authorization(c echo.Context) (uint64, error) {

	token := c.Request().Header.Get("Authorization")
	claims := &model.Claims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return u.jwtKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrSignatureInvalid) {
			return 0, echo.ErrUnauthorized
		}
		return 0, err
	}
	if !parsedToken.Valid {
		return 0, echo.ErrUnauthorized
	}

	return claims.ID, nil
}
func (u *User) SignUp(c echo.Context) error {
	var req request.SignUp
	var userDTO model.User

	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	if err := req.Validate(); err != nil {
		return echo.ErrBadRequest
	}
	if req.FirstName != nil {
		userDTO.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		userDTO.LastName = *req.LastName
	}
	if req.Username != nil {
		userDTO.Username = *req.Username
	}
	if req.Phone != nil {
		userDTO.Phone = *req.Phone
	}
	if req.Password != nil {
		password, err := GetHashOfPassword(*req.Password)
		if err != nil {
			return echo.ErrInternalServerError
		}
		userDTO.Password = password
	}
	if req.Image != nil {
		userDTO.Image = *req.Image
	}
	if req.Bio != nil {
		userDTO.Bio = *req.Bio
	}

	createdUser, err := u.repo.Add(c.Request().Context(), userDTO)
	if err != nil {
		return echo.ErrBadRequest
	}
	return c.JSON(http.StatusCreated, createdUser.ID)

}
func (u *User) Login(c echo.Context) error {
	var req request.Login

	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}

	if err := req.Validate(); err != nil {
		return err
	}
	wantedUsers, err := u.repo.Get(c.Request().Context(), user.GetCommand{Username: req.Username})
	if err != nil {
		return echo.ErrNotFound
	}
	wantedUser := wantedUsers[0]
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(wantedUser.Password), []byte(*req.Password)) != nil {
		return echo.ErrForbidden
	}
	token, err := u.createToken(wantedUser.ID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusAccepted, echo.Map{"token": token, "user": wantedUser})

}
func (u *User) GetUser(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	users, getError := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if getError != nil {
		return echo.ErrBadRequest
	}
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, users[0])
}

func (u *User) ChangeUser(c echo.Context) error {
	var req request.Change
	var cmd user.GetCommand
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	if err := req.Validate(); err != nil {
		return echo.ErrBadRequest
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	if req.Password != nil {
		password, err := GetHashOfPassword(*req.Password)
		if err != nil {
			return err
		}
		cmd.Password = &password
	}
	cmd.ID = &id
	if req.FirstName != nil {
		cmd.FirstName = req.FirstName
	}
	if req.LastName != nil {
		cmd.LastName = req.LastName
	}
	if req.Username != nil {
		cmd.Username = req.Username
	}
	if req.Phone != nil {
		cmd.Phone = req.Phone
	}
	if req.Bio != nil {
		cmd.Bio = req.Bio
	}
	if req.Image != nil {
		cmd.Image = req.Image
	}
	changedUser, changeError := u.repo.Update(c.Request().Context(), cmd)
	if changeError != nil {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, changedUser)
}
func (u *User) DeleteUser(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	deletedUser, deleteError := u.repo.Delete(c.Request().Context(), user.GetCommand{
		ID: &id,
	})
	if deleteError != nil {
		return deleteError
	}
	return c.JSON(http.StatusOK, deletedUser)
}
func (u *User) GetByKey(c echo.Context) error {
	key := c.QueryParam("keyword")
	users, err := u.repo.GetByKey(c.Request().Context(), key)
	if err != nil {
		return err
	}
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, users)
}
func (u *User) GetContacts(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if ID != id {
		return echo.ErrUnauthorized
	}
	if err != nil {
		return echo.ErrBadRequest
	}
	wantedUser, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, wantedUser[0].Contacts)
}

func (u *User) AddContact(c echo.Context) error {
	var req request.AddContact
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	if err := req.Validate(); err != nil {
		return echo.ErrBadRequest
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if ID != id {
		return echo.ErrUnauthorized
	}
	if err != nil {
		return echo.ErrBadRequest
	}
	users, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	contactUser, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: req.ContactID})
	if err != nil {
		return echo.ErrNotFound
	}
	if len(contactUser) == 0 {
		return echo.ErrNotFound
	}

	wantedUser := users[0]
	contact := model.Contact{
		UserID:      wantedUser.ID,
		ContactID:   *req.ContactID,
		ContactName: *req.ContactName,
	}
	Contacts := append(wantedUser.Contacts, contact)

	if _, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: &id, Contacts: &Contacts}); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, contact)
}

func (u *User) DeleteContact(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	contactId, err := strconv.ParseUint(c.Param("contact_id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	users, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	wantedUser := users[0]
	var deletedContact model.Contact
	indexToRemove := -1
	for i, contact := range wantedUser.Contacts {
		if contact.ContactID == contactId {
			deletedContact = contact
			indexToRemove = i
			break
		}
	}
	if indexToRemove == -1 {
		return echo.ErrNotFound
	}
	contacts := append(wantedUser.Contacts[:indexToRemove], wantedUser.Contacts[indexToRemove+1:]...)

	if _, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: &id, Contacts: &contacts}); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, deletedContact)
}

func (u *User) GetChats(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	wantedUser, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if err != nil {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, wantedUser[0].Chats)
}

func (u *User) AddChat(c echo.Context) error {
	var req request.AddChat
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	if err := req.Validate(); err != nil {
		return echo.ErrBadRequest
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if ID != id {
		return echo.ErrUnauthorized
	}
	if err != nil {
		return echo.ErrBadRequest
	}
	users, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	chatUser, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: req.UserID})
	if err != nil {
		return err
	}
	if len(chatUser) == 0 {
		return echo.ErrNotFound
	}

	wantedUser := users[0]
	chat := model.Chat{
		User1:     id,
		User2:     *req.UserID,
		Messages:  *new([]model.Message),
		CreatedAt: time.Time{},
	}
	Chats := append(wantedUser.Chats, chat)
	_, err = u.repo.Update(c.Request().Context(), user.GetCommand{ID: &id, Chats: &Chats})
	if err != nil {
		return err
	}
	//chat.ID = updatedUser.Chats[len(Chats)-1].ID
	chatUserChats := append(chatUser[0].Chats, chat)
	if _, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: req.UserID, Chats: &chatUserChats}); err != nil {
		return err
	}
	updatedUsers, _ := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	return c.JSON(http.StatusOK, updatedUsers[0].Chats[len(updatedUsers[0].Chats)-1])
}

func (u *User) GetChatById(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	chatId, err := strconv.ParseUint(c.Param("chat_id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	wantedUser, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	var wantedChat model.Chat
	if err != nil {
		return err
	}
	for _, chat := range wantedUser[0].Chats {
		if chat.ID == chatId {
			wantedChat = chat
		}
	}
	if wantedChat.ID == 0 {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, wantedChat)
}

func (u *User) DeleteChat(c echo.Context) error {
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	chatId, err := strconv.ParseUint(c.Param("chat_id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	users, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	wantedUser := users[0]
	var deletedChat model.Chat
	indexToRemove := -1
	var temp model.Chat
	for i, chat := range wantedUser.Chats {
		if chat.ID == chatId {
			deletedChat = chat
			indexToRemove = i
			temp = chat
			break
		}
	}
	if indexToRemove == -1 {
		return echo.ErrNotFound
	}
	chats := append(wantedUser.Chats[:indexToRemove], wantedUser.Chats[indexToRemove+1:]...)
	if _, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: &id, Chats: &chats}); err != nil {
		return err
	}
	chatUserId := deletedChat.User2
	chatUserChats, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &chatUserId})
	user2 := chatUserChats[0]
	if err != nil {
		return err
	}
	for i, chat := range user2.Chats {
		if chat.User1 == temp.User1 && chat.User2 == temp.User2 {
			indexToRemove = i
			break
		}
	}
	if indexToRemove == -1 {
		return echo.ErrNotFound
	}
	if indexToRemove == 0 {
		chats = *new([]model.Chat)
	} else {
		chats = append(user2.Chats[:indexToRemove], user2.Chats[indexToRemove+1:]...)
	}
	if _, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: &chatUserId, Chats: &chats}); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, deletedChat)
}

func (u *User) AddMessage(c echo.Context) error {
	var req request.AddMessage
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	chatId, err := strconv.ParseUint(c.Param("chat_id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	users, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	wantedUser := users[0]
	var chat model.Chat
	var index1 int
	var receiverId uint64
	for i, c := range wantedUser.Chats {
		if c.ID == chatId {
			chat = c
			if id == c.User1 {
				receiverId = chat.User2
			} else {
				receiverId = c.User1
			}
			chat.Messages = append(chat.Messages, model.Message{
				ChatID:   chatId,
				Sender:   id,
				Receiver: receiverId,
				Content:  req.Message,
			})
			index1 = i
		}
	}
	wantedUser.Chats[index1] = chat
	updatedUser, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: &id, Chats: &wantedUser.Chats})
	if err != nil {
		return err
	}
	users, err = u.repo.Get(c.Request().Context(), user.GetCommand{ID: &receiverId})
	if len(users) == 0 {
		return echo.ErrNotFound
	}
	receiverUser := users[0]
	var index2 int
	for i, c := range receiverUser.Chats {
		if (c.User1 == id && c.User2 == receiverId) || (c.User1 == receiverId && c.User2 == id) {
			chat = c
			chat.Messages = append(chat.Messages, model.Message{
				ChatID:   chat.ID,
				Sender:   id,
				Receiver: receiverId,
				Content:  req.Message,
			})
			index2 = i
		}
	}
	receiverUser.Chats[index2] = chat
	if _, err := u.repo.Update(c.Request().Context(), user.GetCommand{ID: &receiverId, Chats: &receiverUser.Chats}); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, updatedUser.Chats[index1].Messages[len(updatedUser.Chats[index1].Messages)-1])
}

func (u *User) DeleteMessage(c echo.Context) error {
	var condition model.Message
	ID, err := u.authorization(c)
	if err != nil {
		return echo.ErrUnauthorized
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	if id != ID {
		return echo.ErrUnauthorized
	}
	chatId, err := strconv.ParseUint(c.Param("chat_id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	messageId, err := strconv.ParseUint(c.Param("message_id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	wantedUsers, err := u.repo.Get(c.Request().Context(), user.GetCommand{ID: &id})
	if len(wantedUsers) == 0 {
		return echo.ErrBadRequest
	}
	if err != nil {
		return err
	}
	wantedUser := wantedUsers[0]
	for _, c := range wantedUser.Chats {
		if c.ID == chatId {
			for _, message := range c.Messages {
				if message.ID == messageId {
					condition = model.Message{
						Sender:   message.Sender,
						Receiver: message.Receiver,
						Content:  message.Content,
					}
				}
			}
		}
	}

	_, err = u.repo.DeleteMessage(c.Request().Context(), condition)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, condition)

}

func (u *User) createToken(ID uint64) (string, error) {
	claims := &model.Claims{
		ID: ID,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Hour * 1).Unix(), // Token expiration time
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(u.jwtKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func GetHashOfPassword(simplePassword string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(simplePassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}
func (u *User) Register(g *echo.Group) {
	g.POST("/api/register", u.SignUp)
	g.POST("/api/login", u.Login)
	g.GET("/api/users/:id", u.GetUser)
	g.PATCH("/api/users/:id", u.ChangeUser)
	g.DELETE("/api/users/:id", u.DeleteUser)
	g.GET("/api/users", u.GetByKey)
	g.GET("/api/users/:id/contacts", u.GetContacts)
	g.POST("/api/users/:id/contacts", u.AddContact)
	g.DELETE("/api/users/:id/contacts/:contact_id", u.DeleteContact)
	g.GET("/api/users/:id/chats", u.GetChats)
	g.POST("/api/users/:id/chats", u.AddChat)
	g.GET("/api/users/:id/chats/:chat_id", u.GetChatById)
	g.DELETE("/api/users/:id/chats/:chat_id", u.DeleteChat)
	g.POST("/api/users/:id/chats/:chat_id/messages", u.AddMessage)
	g.DELETE("/api/users/:id/chats/:chat_id/messages/:message_id", u.DeleteMessage)
}
