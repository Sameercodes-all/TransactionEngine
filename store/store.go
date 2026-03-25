package store

import (
	"fmt"
	"sync"
	"transaction-engine/models"
)

type MemoryStore struct {
	mu           sync.RWMutex
	cards        map[string]*models.Card
	transactions []models.Transaction
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		cards:        make(map[string]*models.Card),
		transactions: make([]models.Transaction, 0),
	}
}

func (s *MemoryStore) AddCard(card *models.Card) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cards[card.CardNumber] = card
}

func (s *MemoryStore) GetCard(cardNumber string) (*models.Card, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	card, ok := s.cards[cardNumber]
	return card, ok
}

func (s *MemoryStore) UpdateCardBalance(cardNumber string, newBalance float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	card, ok := s.cards[cardNumber]
	if !ok {
		return fmt.Errorf("card not found")
	}
	card.Balance = newBalance
	return nil
}

func (s *MemoryStore) AddTransaction(tx models.Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transactions = append(s.transactions, tx)
}

func (s *MemoryStore) GetTransactionsByCard(cardNumber string) []models.Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []models.Transaction
	for _, tx := range s.transactions {
		if tx.CardNumber == cardNumber {
			result = append(result, tx)
		}
	}
	return result
}
