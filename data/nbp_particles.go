package data

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type particleStructure struct {
	Particles struct {
		Items []struct {
			ID       int    `json:"id"`
			Name     string `json:"name"`
			ImageURL string `json:"imageUrl"`
		} `json:"items"`
	} `json:"particles"`
}

func ReceiveParticlesMap() map[string]int {

	particleData := make(map[string]int)

	jsonFile, err := os.Open("./nextBP_Particles.json")
	if err != nil {
		fmt.Println("Error reading Particles JSON file! ", err)
	}
	defer jsonFile.Close()

	byteValues, err := io.ReadAll(jsonFile)
	if err != nil {
		fmt.Println("Error reading bytes... ", err)
	}

	var particleEffect particleStructure
	err = json.Unmarshal(byteValues, &particleEffect)
	if err != nil {
		fmt.Println("Error Unmarshalling content... ", err)
	} else {
		for _, item := range particleEffect.Particles.Items {
			particleData[item.Name] = item.ID
		}
	}
	return particleData
}
