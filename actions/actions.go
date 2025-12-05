package actions

import (
	"math/rand"
	"time"
)

var randSource = rand.NewSource(time.Now().UnixNano())
var randGernerator = rand.New(randSource)
var currentMonsterHealth int = MONSTER_HEALTH
var currentPlayerHealth int = PLAYER_HEALTH

func AttackMonster(isSpecialAttack bool) int {
	minAttackvalue := PLAYER_ATTACK_MIN
	maxAtttackvalue := PLAYER_ATTACK_MAX
	if isSpecialAttack {
		minAttackvalue = PLAYER_SPECIAL_ATTACK_MIN
		maxAtttackvalue = PLAYER_SPECIAL_ATTACK_MAX
	}

	dmgValue := generateRandBetween(minAttackvalue, maxAtttackvalue)
	currentMonsterHealth -= dmgValue
	return dmgValue
}

func HealPlayer() int {

	healValue := generateRandBetween(PLAYER_HEAL_MIN, PLAYER_HEAL_MAX)

	healthDiff := PLAYER_HEALTH - currentPlayerHealth
	if healthDiff >= healValue {
		currentPlayerHealth += healValue
		return healValue
	} else {
		currentPlayerHealth = PLAYER_HEALTH
		return healthDiff
	}
}

func AttackPlayer() int {
	minAttackvalue := MONSTER_ATTACK_MIN
	maxAtttackvalue := MONSTER_ATTACK_MAX

	dmgValue := generateRandBetween(minAttackvalue, maxAtttackvalue)
	currentPlayerHealth -= dmgValue
	return dmgValue
}
func GetHealthAmounts() (int, int) {
	return currentPlayerHealth, currentMonsterHealth
}

func generateRandBetween(min int, max int) int {
	return randGernerator.Intn(max-min) + min
}
