package dao

import (
	"github.com/artalkjs/artalk/v2/internal/entity"
)

// FreshAIAgentsTable reports whether this process created the agent table.
// It lets the agent service seed one default persona exactly once.
func (dao *Dao) FreshAIAgentsTable() bool {
	return dao.freshAIAgents
}

func (dao *Dao) CreateAIAgent(agent *entity.AIAgent) error {
	return dao.DB().Create(agent).Error
}

func (dao *Dao) UpdateAIAgent(agent *entity.AIAgent) error {
	return dao.DB().Save(agent).Error
}

func (dao *Dao) DeleteAIAgent(agent *entity.AIAgent) error {
	return dao.DB().Delete(agent).Error
}

func (dao *Dao) FindAIAgent(id uint) entity.AIAgent {
	var agent entity.AIAgent
	if id == 0 {
		return agent
	}
	dao.DB().First(&agent, id)
	return agent
}

func (dao *Dao) FindAllAIAgents() []entity.AIAgent {
	var agents []entity.AIAgent
	dao.DB().Order("priority DESC, id ASC").Find(&agents)
	return agents
}

func (dao *Dao) FindEnabledAIAgents() []entity.AIAgent {
	var agents []entity.AIAgent
	dao.DB().Where("enabled = ?", true).Order("priority DESC, id ASC").Find(&agents)
	return agents
}

func (dao *Dao) FindAIAgentByUserID(userID uint) entity.AIAgent {
	var agent entity.AIAgent
	if userID == 0 {
		return agent
	}
	dao.DB().Where("user_id = ?", userID).First(&agent)
	return agent
}

func (dao *Dao) FindAIAgentByEmail(email string) entity.AIAgent {
	var agent entity.AIAgent
	if email == "" {
		return agent
	}
	dao.DB().Where("LOWER(email) = LOWER(?)", email).First(&agent)
	return agent
}
