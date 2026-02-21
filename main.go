package main

import (
	"TF2_Catch/data"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// ITEM Structs related to certain SITE

type NbpItemStats struct {
	Resolve struct {
		ImageURL   string `json:"imageUrl"`
		MarketName string `json:"marketName"`
		Name       string `json:"name"`
		Quality    struct {
			Name string `json:"name"`
		} `json:"quality"`
		Price struct {
			Community struct {
				Value     float64 `json:"value"`
				ValueHigh float64 `json:"valueHigh"`
				Usd       float64 `json:"usd"`
			} `json:"community"`
		} `json:"price"`
		Particle struct {
			Name string `json:"name"`
		} `json:"particle"`
		Craftable bool `json:"craftable"`
	} `json:"resolve"`
}

type stnItemStats struct {
	Results []struct {
		Hits []struct {
			Name          string `json:"name"`
			StockLevel    int    `json:"stock_level"`
			PriceAsString string `json:"price_as_string"`
			PageURL       string `json:"page_url"`
			ImageURL      string `json:"image_url"`
		} `json:"hits"`
	} `json:"results"`
}

// PrettyPrint just for testing received data
//func PrettyPrint(i interface{}) string {
//
//	s, _ := json.MarshalIndent(i, "", "\t")
//
//	return string(s)
//
//}

// part 1 for hashing
func stringTimestamp() string {
	stringTimestamp := strconv.FormatInt(time.Now().Unix(), 10)
	return stringTimestamp
}

// hashing for headers
func getHash(timestamp string) string {
	text := timestamp + "/" + "440"
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

// Initiate Session
var client = &http.Client{
	Timeout: 10 * time.Second,
}

// GET KEY PRICE STATS

type KeyDetails []struct {
	URL string `json:"url"`
	Pp  int    `json:"pp"`
}

func keyPrice() (KeyDetails, error) {
	var resultKeyStats KeyDetails
	mannCoKeyUrl := "https://mannco.store/items/get?quality=Unique&search=Mann%20Co.%20Supply%20Crate%20Key&price=DESC&page=0&i=0&game=440&effect=&type=TF_T&skip=0"
	req, err := http.NewRequest("GET", mannCoKeyUrl, nil)
	if err != nil {
		fmt.Println(err)
		return resultKeyStats, fmt.Errorf("[MANNCO.STORE-Key-Stats] error creating request: %w", err)
	}
	req.Header.Add("accept", "*/*")
	req.Header.Add("accept-language", "en-US,en;q=0.5")
	req.Header.Add("priority", "u=1, i")
	req.Header.Add("referer", "https://mannco.store/tf2?&quality=Unique&search=Mann%20Co.%20Supply%20Crate%20Key&page=1&type=TF_T")
	req.Header.Add("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return resultKeyStats, fmt.Errorf("[MANNCO.STORE-Key-Stats] HTTP request failed on: %w", err)
	}
	fmt.Printf("%s - MANNCO.STORE-Key-Stats \n", res.Status)
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return resultKeyStats, fmt.Errorf("[MANNCO.STORE-Key-Stats] error reading body: %w", err)
	}
	if err := json.Unmarshal(data, &resultKeyStats); err != nil {
		return resultKeyStats, fmt.Errorf("[MANNCO.STORE-Key-Stats] cannot unmarshal: %w", err)
	}
	return resultKeyStats, nil
}

// BACKPACK.TF FUNCTION //
func BackpackTF(url string) (NbpItemStats, error) {
	var resultBACKPACK NbpItemStats

	bpSearchUrl := url

	req, err := http.NewRequest("GET", bpSearchUrl, nil)
	if err != nil {
		fmt.Println(err)
		return resultBACKPACK, fmt.Errorf("[BACKPACK.TF] error creating request: %w", err)
	}

	timestamp := stringTimestamp()
	req.Header.Add("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:145.0) Gecko/20100101 Firefox/145.0")
	req.Header.Add("Accept", "application/json, text/plain, */*")
	req.Header.Add("Accept-Language", "en-US,en;q=0.5")
	req.Header.Add("X-HMAC-Timestamp", timestamp)
	req.Header.Add("X-App-Context", "440")
	req.Header.Add("X-HMAC-Hash", getHash(timestamp))
	req.Header.Add("Sec-Fetch-Dest", "empty")
	req.Header.Add("Sec-Fetch-Mode", "cors")
	req.Header.Add("Sec-Fetch-Site", "same-origin")
	req.Header.Add("Connection", "keep-alive")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return resultBACKPACK, fmt.Errorf("[BACKPACK.TF] HTTP request failed on: %w", err)
	}
	fmt.Printf("%s - BACKPACK.TF \n", res.Status)
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return resultBACKPACK, fmt.Errorf("[BACKPACK.TF] error reading body: %w", err)
	}
	if err := json.Unmarshal(data, &resultBACKPACK); err != nil {
		return resultBACKPACK, fmt.Errorf("[BACKPACK.TF] cannot unmarshal: %w", err)
	}
	return resultBACKPACK, nil
}

// STNTRADING.TF FUNCTION //
func STNTrading(query string) (stnItemStats, error) {

	var resultSTN stnItemStats

	payload := strings.NewReader(fmt.Sprintf(`[{"indexName":"products","params":{"page":0,"hitsPerPage":10,"query": "%s","tagFilters":""}}]`, query))

	stnrRequestURL := "https://stntrading.eu/api/search"

	req, err := http.NewRequest("POST", stnrRequestURL, payload)
	if err != nil {
		fmt.Println(err)
		return resultSTN, fmt.Errorf("error creating request: %w", err)
	}

	// STN HEADERS
	req.Header.Add("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:145.0) Gecko/20100101 Firefox/145.0")
	req.Header.Add("Accept", "*/*")
	req.Header.Add("Accept-Language", "en-US,en;q=0.5")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Origin", "https://stntrading.eu")
	req.Header.Add("Alt-Used", "stntrading.eu")
	req.Header.Add("Connection", "keep-alive")
	req.Header.Add("Sec-Fetch-Dest", "empty")
	req.Header.Add("Sec-Fetch-Mode", "cors")
	req.Header.Add("Sec-Fetch-Site", "same-origin")
	req.Header.Add("Priority", "u=4")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return resultSTN, fmt.Errorf("[STN.TF] HTTP request failed on: %w", err)
	}
	fmt.Printf("%s - STNTRADING.EU \n", res.Status)
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return resultSTN, fmt.Errorf("[STN.TF] error reading body: %w", err)
	}
	if err := json.Unmarshal(data, &resultSTN); err != nil {
		return resultSTN, fmt.Errorf("[STN.TF] cannot unmarshal: %w", err)
	}
	return resultSTN, nil
}

// Global variables
var unusualParticles map[string]int

func runDiscordBot() {
	token := "ADD-YOUR-DISCORD-BOT-TOKEN"
	discord, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal(err)
	}
	discord.AddHandler(newMessage)
	discord.Open()
	defer discord.Close()

	fmt.Println("Bot running...")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

func newMessage(discord *discordgo.Session, message *discordgo.MessageCreate) {

	if message.Author.ID == discord.State.User.ID {
		return
	}

	unusualChannel := "ADD-YOUR-CHANNEL-ID"
	australiumChannel := "ADD-YOUR-CHANNEL-ID"
	otherChannel := "ADD-YOUR-CHANNEL-ID"
	calculatorChannel := "ADD-YOUR-CHANNEL-ID"
	requestUrl := "https://next.backpack.tf/cors/_stats/bundle?"
	backpackProductURL := "https://next.backpack.tf/stats?"
	var (
		// BP variables for STATS
		itemNameEncoded string = "N/A"
		effectName      string = "N/A"
		nameBP          string = "N/A"
		//quality string = "N/A"
		effectBP        string  = "N/A"
		imageBP         string  = "N/A"
		priceLowBP      float64 = 0.00
		priceHighBP     float64 = 0.00
		priceDollarsBP  float64 = 0.00
		itemConditionBP bool    = false
		// STN variables for STATS
		stnQuery   string = "N/A"
		priceSTN   string = "N/A"
		stockStn   int    = 0
		pageurlSTN string = ""
	)

	switch {

	case message.ChannelID == unusualChannel && strings.HasPrefix(message.Content, "!"): ////////// UNUSUAL channel

		commandParts := strings.SplitN(message.Content, " ", 2)
		if len(commandParts) < 2 {
			discord.ChannelMessageSend(unusualChannel, "Incomplete command, TRY ex: ```!Strange Unusual Strikeout / Disco Beat Down```")
			return
		}
		command := strings.ToLower(commandParts[0])
		restOfMessage := commandParts[1]

		parts := strings.SplitN(restOfMessage, " / ", 2)
		if len(parts) < 2 {
			discord.ChannelMessageSend(unusualChannel, "Incomplete command, TRY ex: ```!Strange Unusual Strikeout / Disco Beat Down```")
			return
		}

		if command == "!unusual" {
			requestUrl += "quality=Unusual"
			backpackProductURL += "quality=Unusual"
		} else if command == "!strange" {
			requestUrl += "quality=Unusual&elevatedQuality=Strange"
			backpackProductURL += "quality=Unusual&elevatedQuality=Strange"
		} else {
			discord.ChannelMessageSend(unusualChannel, "Invalid command...Try ```!Strange Unusual(or)Unusual [item] / [effect]")
			return
		}

		itemNameEncoded = strings.TrimPrefix(parts[0], "Unusual ")
		effectName = parts[1]
		bpItemName := strings.ReplaceAll(itemNameEncoded, " ", "%20")
		requestUrl += "&item=" + bpItemName
		backpackProductURL += "&item=" + bpItemName

		if command == "!unusual" {
			stnQuery = fmt.Sprintf("Unusual %s %s", effectName, itemNameEncoded)
		} else {
			stnQuery = fmt.Sprintf("Strange Unusual %s %s", effectName, itemNameEncoded)
		}

		if particleID, ok := unusualParticles[effectName]; ok {
			id := strconv.Itoa(particleID)
			requestUrl += "&priceindex=" + id
			backpackProductURL += "&priceindex=" + id
		} else {
			fmt.Println("Error finding particle ID...")
			discord.ChannelMessageSend(unusualChannel, fmt.Sprintf("Error finding particle ID...[```%s```]", effectName))
			return
		}

		bpItemData, BPerr := BackpackTF(requestUrl)
		stnItemData, STNerr := STNTrading(stnQuery)

		if BPerr != nil {
			fmt.Print("no data received to bpItemData")
			discord.ChannelMessageSend(unusualChannel, "[BP] Error, no data regard requested product...")
		} else {
			// BP variables for STATS
			nameBP = bpItemData.Resolve.MarketName
			//quality := bpItemData.Resolve.Quality
			effectBP = bpItemData.Resolve.Particle.Name
			imageBP = bpItemData.Resolve.ImageURL
			priceLowBP = bpItemData.Resolve.Price.Community.Value
			priceHighBP = bpItemData.Resolve.Price.Community.ValueHigh
			priceDollarsBP = bpItemData.Resolve.Price.Community.Usd
			itemConditionBP = bpItemData.Resolve.Craftable
		}
		if STNerr != nil {
			fmt.Print("no data received to stnItemData")
			discord.ChannelMessageSend(unusualChannel, "[STN] Error, no data regard requested product...")
		} else {
			if len(stnItemData.Results) > 0 && len(stnItemData.Results[0].Hits) > 0 {
				for _, hit := range stnItemData.Results[0].Hits {
					if strings.Contains(strings.ToLower(hit.Name), strings.ToLower(stnQuery)) {
						priceSTN = hit.PriceAsString
						stockStn = hit.StockLevel
						pageurlSTN = hit.PageURL
						break
					}
				}
			}
		}
		embed := &discordgo.MessageEmbed{
			Title: fmt.Sprintf("%s ✨ **%s** ✨", nameBP, effectBP),
			Color: 0x8650AC,
			Fields: []*discordgo.MessageEmbedField{
				{
					Name:   "🌐  **Backpack.tf STATS:**  🌐",
					Value:  fmt.Sprintf("\n🔑  Community PRICE: **%.2f-%.2f** keys\n💵  Cash Price: **%.2f $**\n⚒️  Craftable: **%t**\n🔗  BP.tf URL:\n%s", priceLowBP, priceHighBP, priceDollarsBP, itemConditionBP, backpackProductURL),
					Inline: false,
				},
				{
					Name:   "🌐  **STNtrading.eu STATS:**  🌐",
					Value:  fmt.Sprintf("\n🔑  STN Price: **%s (BUY NOW)**\n 🔋  STN Stock: **%d** \n 🔗  STN URL:\nhttps://stntrading.eu%s", priceSTN, stockStn, pageurlSTN),
					Inline: false,
				},
			},
			Thumbnail: &discordgo.MessageEmbedThumbnail{
				URL: imageBP,
			},
			Footer: &discordgo.MessageEmbedFooter{
				Text: "Made by the Icy Engineer @ 2025",
			},
		}
		if embed != nil {
			discord.ChannelMessageSendEmbed(unusualChannel, embed)
		} else {
			discord.ChannelMessageSend(unusualChannel, "Error no data to send...😒")
		}
	case message.ChannelID == australiumChannel && strings.HasPrefix(message.Content, "!"): ////////// Australium channel
		// requestUrl := "https://next.backpack.tf/cors/_stats/bundle?"
		// backpackProductURL := "https://next.backpack.tf/stats?"

		commandParts := strings.SplitN(message.Content, " ", 2)
		if len(commandParts) < 2 {
			discord.ChannelMessageSend(australiumChannel, "Incomplete command, TRY ex: !Australium/Golden [item]")
			return
		}

		itemName := commandParts[1]
		itemNameEncoded = strings.ReplaceAll(itemName, " ", "%20")
		command := strings.ToLower(commandParts[0])

		if command == "!golden" {
			requestUrl += fmt.Sprintf("item=Golden%%20%s&quality=Strange", itemNameEncoded)
			backpackProductURL += fmt.Sprintf("item=Golden%%20%s&quality=Strange", itemNameEncoded)
			stnQuery = fmt.Sprintf("Golden %s", itemName)
			imageBP = ""
		} else if command == "!australium" {
			requestUrl += fmt.Sprintf("item=%s&quality=Strange&australium=true", itemNameEncoded)
			backpackProductURL += fmt.Sprintf("item=%s&quality=Strange&australium=true", itemNameEncoded)
			stnQuery = fmt.Sprintf("Strange Australium %s", itemName)
			imageBP = "https://api.backpack.tf"
		}

		bpItemData, BPerr := BackpackTF(requestUrl)
		stnItemData, STNerr := STNTrading(stnQuery)

		if BPerr != nil {
			fmt.Print("no data received to bpItemData")
			discord.ChannelMessageSend(australiumChannel, "[BP] Error, no data regard requested product...")
		} else {
			// BP variables for STATS
			nameBP = bpItemData.Resolve.MarketName
			//quality := bpItemData.Resolve.Quality
			effectBP = bpItemData.Resolve.Particle.Name
			imageBP += bpItemData.Resolve.ImageURL
			priceLowBP = bpItemData.Resolve.Price.Community.Value
			priceHighBP = bpItemData.Resolve.Price.Community.ValueHigh
			priceDollarsBP = bpItemData.Resolve.Price.Community.Usd
			itemConditionBP = bpItemData.Resolve.Craftable
		}
		if STNerr != nil {
			fmt.Print("no data received to stnItemData")
			discord.ChannelMessageSend(australiumChannel, "[STN] Error, no data regard requested product...")
		} else {
			// Nu-mi place deloc iterarea asta
			if len(stnItemData.Results) > 0 && len(stnItemData.Results[0].Hits) > 0 {
				for _, hit := range stnItemData.Results[0].Hits {
					if strings.Contains(strings.ToLower(hit.Name), strings.ToLower(stnQuery)) {
						priceSTN = hit.PriceAsString
						stockStn = hit.StockLevel
						pageurlSTN = hit.PageURL
						break
					}
				}
			}
		}
		embed := &discordgo.MessageEmbed{
			Title: fmt.Sprintf("%s", nameBP),
			Color: 0xA66F16,
			Fields: []*discordgo.MessageEmbedField{
				{
					Name:   "🌐  **Backpack.tf STATS:**  🌐",
					Value:  fmt.Sprintf("\n🔑  Community PRICE: **%.2f-%.2f** keys\n💵  Cash Price: **%.2f $**\n⚒️  Craftable: **%t**\n🔗  BP.tf URL:\n%s", priceLowBP, priceHighBP, priceDollarsBP, itemConditionBP, backpackProductURL),
					Inline: false,
				},
				{
					Name:   "🌐  **STNtrading.eu STATS:**  🌐",
					Value:  fmt.Sprintf("\n🔑  STN Price: **%s (BUY NOW)**\n 🔋  STN Stock: **%d** \n 🔗  STN URL:\nhttps://stntrading.eu%s", priceSTN, stockStn, pageurlSTN),
					Inline: false,
				},
			},
			Thumbnail: &discordgo.MessageEmbedThumbnail{
				URL: imageBP,
			},
			Footer: &discordgo.MessageEmbedFooter{
				Text: "Made by the Icy Engineer @ 2025",
			},
		}
		if embed != nil {
			discord.ChannelMessageSendEmbed(australiumChannel, embed)
		} else {
			discord.ChannelMessageSend(australiumChannel, "Error no data to send...😒")
		}
	case message.ChannelID == otherChannel && strings.HasPrefix(message.Content, "!"): ///////// Other channel

		// requestUrl := "https://next.backpack.tf/cors/_stats/bundle?"
		// backpackProductURL := "https://next.backpack.tf/stats?"
		var embedColor int

		commandParts := strings.SplitN(message.Content, " ", 2)
		if len(commandParts) < 2 {
			discord.ChannelMessageSend(otherChannel, "Incomplete command, TRY ex: !Unique/Strange/Collector's... etc [item]")
			return
		}

		command := strings.ToLower(commandParts[0])
		itemQuality := strings.ReplaceAll(command, "!", "")
		requestUrl += "quality=" + itemQuality

		itemName := commandParts[1]
		itemNameEncoded = strings.ReplaceAll(itemName, " ", "%20")
		requestUrl += "&item=" + itemNameEncoded
		backpackProductURL += fmt.Sprintf("item=%s&quality=%s", itemNameEncoded, itemQuality)

		if command == "!unique" {
			stnQuery = fmt.Sprintf("%s", itemName)
		} else {
			stnQuery = fmt.Sprintf("%s %s", itemQuality, itemName)
		}
		switch {
		case command == "!normal":
			embedColor = 0xB2B2B2
		case command == "!unique":
			embedColor = 0xFFD700
		case command == "!vintage":
			embedColor = 0x476291
		case command == "!genuine":
			embedColor = 0x4D7455
		case command == "!strange":
			embedColor = 0xCF6A32
		case command == "!haunted":
			embedColor = 0x38F3AB
		case command == "!collector's":
			embedColor = 0xAA0000
		case command == "!decorated":
			embedColor = 0xFAFAFA
		case command == "!community":
			embedColor = 0x70B04A
		case command == "!self-Made":
			embedColor = 0x70B04A
		case command == "!valve":
			embedColor = 0xA50F79
		default:
			embedColor = 0x27C5F5
		}

		bpItemData, BPerr := BackpackTF(requestUrl)
		stnItemData, STNerr := STNTrading(stnQuery)

		if BPerr != nil {
			fmt.Print("no data received to bpItemData")
			discord.ChannelMessageSend(otherChannel, "[BP] Error, no data regard requested product...")
		} else {
			// BP variables for STATS
			nameBP = bpItemData.Resolve.MarketName
			//quality := bpItemData.Resolve.Quality
			effectBP = bpItemData.Resolve.Particle.Name
			imageBP = bpItemData.Resolve.ImageURL
			priceLowBP = bpItemData.Resolve.Price.Community.Value
			priceHighBP = bpItemData.Resolve.Price.Community.ValueHigh
			priceDollarsBP = bpItemData.Resolve.Price.Community.Usd
			itemConditionBP = bpItemData.Resolve.Craftable
		}
		if STNerr != nil {
			fmt.Print("no data received to stnItemData")
			discord.ChannelMessageSend(otherChannel, "[STN] Error, no data regard requested product...")
		} else {

			if len(stnItemData.Results) > 0 && len(stnItemData.Results[0].Hits) > 0 {
				for _, hit := range stnItemData.Results[0].Hits {
					if strings.Contains(strings.ToLower(hit.Name), strings.ToLower(stnQuery)) {
						priceSTN = hit.PriceAsString
						stockStn = hit.StockLevel
						pageurlSTN = hit.PageURL
						break
					}
				}
			}
		}
		embed := &discordgo.MessageEmbed{
			Title: fmt.Sprintf("%s", nameBP),
			Color: embedColor,
			Fields: []*discordgo.MessageEmbedField{
				{
					Name:   "🌐  **Backpack.tf STATS:**  🌐",
					Value:  fmt.Sprintf("\n🔑  Community PRICE: **%.2f-%.2f** keys\n💵  Cash Price: **%.2f $**\n⚒️  Craftable: **%t**\n🔗  BP.tf URL:\n%s", priceLowBP, priceHighBP, priceDollarsBP, itemConditionBP, backpackProductURL),
					Inline: false,
				},
				{
					Name:   "🌐  **STNtrading.eu STATS:**  🌐",
					Value:  fmt.Sprintf("\n🔑  STN Price: **%s (BUY NOW)**\n 🔋  STN Stock: **%d** \n 🔗  STN URL:\nhttps://stntrading.eu%s", priceSTN, stockStn, pageurlSTN),
					Inline: false,
				},
			},
			Thumbnail: &discordgo.MessageEmbedThumbnail{
				URL: imageBP,
			},
			Footer: &discordgo.MessageEmbedFooter{
				Text: "Made by the Icy Engineer @ 2025",
			},
		}
		if embed != nil {
			discord.ChannelMessageSendEmbed(otherChannel, embed)
		} else {
			discord.ChannelMessageSend(otherChannel, "Error no data to send...😒")
		}
	case message.ChannelID == calculatorChannel && (strings.HasPrefix(message.Content, "!key") || strings.HasPrefix(message.Content, "!count")): ////// Calculator Channel

		var (
			keyUSD   float64
			keyMetal float64
		)
		commandParts := strings.SplitN(message.Content, " ", 2)
		if len(commandParts) < 2 {
			discord.ChannelMessageSend(calculatorChannel, "Incomplete command, TRY ex: !Please type !key or !count [number] ex: 12.00, 42.52, 512.20 etc.")
			return
		}
		command := commandParts[1]
		value, err := strconv.ParseFloat(command, 64)
		if err != nil {
			fmt.Println("Error converting value from key...", err)
			discord.ChannelMessageSend(calculatorChannel, "Please type !key or !count [number] ex: 12.00, 42.52, 512.20 etc.")
		}

		keyStats, err := keyPrice()
		if err != nil {
			fmt.Println("No data received from KeyStats...")
			discord.ChannelMessageSend(calculatorChannel, "[KEY-PRICE] Error, no data available right now!")
		} else {
			keyUSD = float64(keyStats[0].Pp) / 100
			keyMetal = 57.72
		}
		if strings.ToLower(commandParts[0]) == "!count" {
			discord.ChannelMessageSend(calculatorChannel, fmt.Sprintf("```🟢 You got %.2f keys in %.2f $  (Key Price = %.2f)```", value/keyUSD, value, keyUSD))
		} else {
			keyCalculator := fmt.Sprintf("```🔑 Key Price [%.2f$] [%.2f metal] 🔑\n\n💲Cash: %.2f $\n🔩 Metal: %.2f refined\n```", keyUSD*value, keyMetal*value, keyUSD*value, keyMetal*value)
			discord.ChannelMessageSend(calculatorChannel, keyCalculator)
		}
	default:
		return
	}
}

func main() {
	unusualParticles = data.ReceiveParticlesMap()
	if len(unusualParticles) != 0 {
		runDiscordBot()
	} else {
		log.Println("Error getting particles data")
	}

}
