package main

import (
	"fmt"

	"github.com/adolejerry/monsterslayer/actions"
	"github.com/adolejerry/monsterslayer/interactions"
)

var currentRound int = 0
var gameRounds = []interactions.RoundData{}

func main() {
	startGame()

	winner := "" // "can be Player or Monster"

	for winner == "" {
		winner = executeRound()
	}

	endGame(winner)
}

func startGame() {
	interactions.PrintGreeting()
}

func executeRound() string {
	currentRound++
	isSpecialRound := currentRound%3 == 0

	interactions.ShowAvailableActions(isSpecialRound)
	userChoice := interactions.GetPlayerChoice(isSpecialRound)

	var playerAttackDmg int
	var playerHealvalue int
	var monsterAttackDmg int

	fmt.Println(userChoice)

	switch userChoice {
	case "ATTACK":
		playerAttackDmg = actions.AttackMonster(false)

	case "HEAL":
		playerHealvalue = actions.HealPlayer()

	default:
		playerAttackDmg = actions.AttackMonster(true)
	}

	monsterAttackDmg = actions.AttackPlayer()

	playerHealth, monsterHealth := actions.GetHealthAmounts()

	roundData := interactions.RoundData{
		Action:           userChoice,
		PlayerHealth:     playerHealth,
		MonsterHealth:    monsterHealth,
		PlayerAttackDmg:  playerAttackDmg,
		PlayerHealValue:  playerHealvalue,
		MonsterAttackDmg: monsterAttackDmg,
	}

	interactions.PrintRoundStatistics(&roundData)

	gameRounds = append(gameRounds, roundData)

	if playerHealth <= 0 {
		return "MONSTER"
	} else if monsterHealth <= 0 {
		return "PLAYER"
	}

	return ""
}

func endGame(winner string) {
	interactions.DeclearWinner(winner)
	interactions.WriteLogFile(&gameRounds)
}
