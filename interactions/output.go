package interactions

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/common-nighthawk/go-figure"
)

type RoundData struct {
	Action           string
	PlayerAttackDmg  int
	PlayerHealValue  int
	MonsterAttackDmg int
	PlayerHealth     int
	MonsterHealth    int
}

func PrintGreeting() {
	asviiFigure := figure.NewFigure("MONSTER SLAYER!!!!", "", true)
	asviiFigure.Print()
	fmt.Println("Starting new game!!")
	fmt.Println("Goodluck")
}

func ShowAvailableActions(specialAvailable bool) {
	fmt.Println("Please Choose your action")
	fmt.Println("------------------------")
	fmt.Println("(1) Attack Monster")
	fmt.Println("(2) Heal")

	if specialAvailable {
		fmt.Println("(3) Special Attack")
	}
}

func DeclearWinner(winner string) {
	fmt.Println("------------------------")
	asciiFigure := figure.NewColorFigure("GAME OVER!", "", "red", true)
	asciiFigure.Print()
	fmt.Println("------------------------")
	fmt.Printf("%v won!\n", winner)
}

func PrintRoundStatistics(roundData *RoundData) {
	switch roundData.Action {
	case "ATTACK":
		fmt.Printf("Player attacked monster for %v damage.\n", roundData.PlayerAttackDmg)
	case "SPECIAL_ATTACK":
		fmt.Printf("Player performed a strong attack against monster for %v damage.\n", roundData.PlayerAttackDmg)
	default:
		fmt.Printf("Player healed for %v.\n", roundData.PlayerHealValue)
	}

	fmt.Printf("Monster attacked player for %v damage.\n", roundData.MonsterAttackDmg)
	fmt.Printf("Player health: %v\n", roundData.PlayerHealth)
	fmt.Printf("Monster health: %v\n", roundData.MonsterHealth)

}
func WriteLogFile(rounds *[]RoundData) {
	exPath, err := os.Executable()
	if err != nil {
		fmt.Println("Saving a log file failed. Exiting.")
		return
	}

	exPath = filepath.Dir(exPath)

	file, err := os.Create(exPath + "/gamelog.txt")
	// file, err := os.Create("Gamelog.txt")

	if err != nil {
		fmt.Println("Saving a log file failed. Exiting.")
		return
	}

	for index, value := range *rounds {
		logEntry := map[string]string{
			"Round":                 fmt.Sprint(index + 1),
			"Action":                value.Action,
			"Player Attack Damage":  fmt.Sprint(value.PlayerAttackDmg),
			"Player Heal Value":     fmt.Sprint(value.PlayerHealValue),
			"Monster Attack Damage": fmt.Sprint(value.MonsterAttackDmg),
			"Player Health Value":   fmt.Sprint(value.PlayerHealth),
			"Monster Health Value":  fmt.Sprint(value.MonsterHealth),
		}
		logLine := fmt.Sprintln(logEntry)
		_, err = file.WriteString(logLine)

		if err != nil {
			fmt.Println("Writing into log file failed. Exiting.")
			continue
		}
	}
	file.Close()
	fmt.Println("Wrote Data To Log!")
}
