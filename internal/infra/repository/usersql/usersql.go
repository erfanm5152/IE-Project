package usersql

import (
	"context"
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"project/internal/domain/model"
	"project/internal/domain/repository/user"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Add(ctx context.Context, model model.User) (model.User, error) {
	tx := r.db.WithContext(ctx).Create(&model)
	if tx.Error != nil {
		return model, tx.Error
	}
	return model, tx.Error
}

func (r *Repository) Get(ctx context.Context, cmd user.GetCommand) ([]model.User, error) {
	var models []model.User
	var chats []model.Chat
	var condition model.User
	if cmd.ID != nil {
		condition.ID = *cmd.ID
	}
	if cmd.Username != nil {
		condition.Username = *cmd.Username
	}
	if tx := r.db.Where(&condition).Preload("Chats").Preload("Contacts").Find(&models); tx.Error != nil {
		return nil, tx.Error
	}
	if tx := r.db.Preload("Messages").Find(&chats); tx.Error != nil {
		return nil, tx.Error
	}
	//for _, m := range models {
	//	for _, c := range m.Chats {
	//		for _, chat := range chats {
	//			if c.ID == chat.ID {
	//				c.Messages = append(c.Messages, chat.Messages...)
	//				fmt.Println(c.Messages)
	//				fmt.Println(chat.Messages)
	//			}
	//		}
	//	}
	//}
	for i1, m := range models {
		for i2, c := range m.Chats {
			for i3, chat := range chats {
				if c.ID == chat.ID {
					models[i1].Chats[i2].Messages = append(models[i1].Chats[i2].Messages, chats[i3].Messages...)
				}
			}
		}
	}

	if len(models) == 0 {
		return nil, errors.New("NotFound")
	}
	return models, nil
}

func (r *Repository) Update(ctx context.Context, cmd user.GetCommand) (model.User, error) {
	var condition model.User
	var userDto model.User
	if cmd.ID != nil {
		condition.ID = *cmd.ID
	}
	if tx := r.db.Where(&condition).Preload("Chats").Preload("Contacts").Find(&userDto); tx.Error != nil {
		return userDto, tx.Error
	}
	if cmd.FirstName != nil {
		userDto.FirstName = *cmd.FirstName
	}
	if cmd.LastName != nil {
		userDto.LastName = *cmd.LastName
	}
	if cmd.Phone != nil {
		userDto.Phone = *cmd.Phone
	}
	if cmd.Password != nil {
		userDto.Password = *cmd.Password
	}
	if cmd.Image != nil {
		userDto.Image = *cmd.Image
	}
	if cmd.Bio != nil {
		userDto.Bio = *cmd.Bio
	}
	if cmd.Username != nil {
		userDto.Username = *cmd.Username
	}

	if cmd.Contacts != nil {
		if len(userDto.Contacts) > len(*cmd.Contacts) {
			for i, contact := range *cmd.Contacts {
				if contact.ID != userDto.Contacts[i].ID {
					if tx := r.db.Delete(model.Contact{}, userDto.Contacts[i].ID); tx.Error != nil {
						return model.User{}, tx.Error
					}
				}
			}
			if len(*cmd.Contacts) == 0 {
				if tx := r.db.Delete(&userDto.Contacts[0]); tx.Error != nil {
					return model.User{}, tx.Error
				}
			}
		}
		userDto.Contacts = *cmd.Contacts
	}
	if cmd.Chats != nil {
		if len(userDto.Chats) > len(*cmd.Chats) {
			for i, chat := range *cmd.Chats {
				if chat.ID != userDto.Chats[i].ID {
					if tx := r.db.Delete(model.Chat{}, userDto.Chats[i].ID); tx.Error != nil {
						return model.User{}, tx.Error
					}
				}
			}
			if len(*cmd.Chats) == 0 {
				if tx := r.db.Delete(&userDto.Chats[0]); tx.Error != nil {
					return model.User{}, tx.Error
				}
			}
		}
		userDto.Chats = *cmd.Chats
	}

	if tx := r.db.Session(&gorm.Session{FullSaveAssociations: true}).Save(&userDto); tx.Error != nil {
		return model.User{}, tx.Error
	}
	return userDto, nil
}

func (r *Repository) Delete(ctx context.Context, cmd user.GetCommand) (model.User, error) {
	var condition model.User
	var userDtos []model.User
	if cmd.ID != nil {
		condition.ID = *cmd.ID
	}
	if tx := r.db.Where(&condition).Find(&userDtos); tx.Error != nil {
		return model.User{}, tx.Error
	}
	if len(userDtos) == 0 {
		return model.User{}, echo.ErrNotFound
	}
	if tx := r.db.Select("Chats", "Contacts").Delete(&userDtos[0]); tx.Error != nil {
		return model.User{}, tx.Error
	}
	return userDtos[0], nil
}

func (r *Repository) GetByKey(ctx context.Context, key string) ([]model.User, error) {
	var users []model.User
	if err := r.db.Where("username LIKE ?", "%"+key+"%").Preload("Chats").Preload("Contacts").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *Repository) DeleteMessage(ctx context.Context, condition model.Message) (model.Message, error) {
	if tx := r.db.Where(&condition).Delete(&condition); tx.Error != nil {
		return model.Message{}, tx.Error
	}
	return condition, nil
}
