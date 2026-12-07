package telegrambotlib

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	cl "github.com/serg-2/libs-go/commonlib"
	js "github.com/serg-2/libs-go/jsonlib"
)

const MAXIMUM_TRACK_IN_PLAYLIST_SIZE = 7

type PersistentReplyKeyboard struct {
	tgbotapi.ReplyKeyboardMarkup
	IsPersistent bool `json:"is_persistent,omitempty"`
}

// CheckAndGetCommand - Checks command and get it.
func CheckAndGetCommand(message string, commandsP *[]CommandStruct) (string, []string) {
	var command string
	var arguments []string = make([]string, 0)

	// Check too long message
	if len(message) > MAX_INPUT_MESSAGE_SIZE_FOR_COMMAND {
		return "", nil
	}

	// Too many spaces
	if len(strings.Split(message, " ")) > MAXIMUM_SPACES_IN_COMMAND {
		log.Printf("Too many spaces.(%d)\n", MAXIMUM_SPACES_IN_COMMAND)
		return "", nil
	}

	// Split message
	splittedMessage := strings.Split(message, " ")

	// Extract arguments
	if len(splittedMessage) > 1 {
		arguments = splittedMessage[1:]
	}

	command = strings.ToLower(splittedMessage[0])

	if len(command) > 1 {
		if string(command[0]) == "/" {
			command = command[1:]
		}
	}

	// Convert alias to command
	command = getCommandFromAliases(command, commandsP)
	// Check command exists
	if command == "" {
		log.Printf("Command not found ***%s***\n", command)
		return "", nil
	}

	// Find arguments and existence in map
	argsRange, found := getCommandRange(command, commandsP)

	// Check command exists
	if !found {
		log.Printf("Command range not found ***%s***\n", command)
		return "", nil
	}

	// Check number of arguments is ok
	if len(arguments) < argsRange.Min || len(arguments) > argsRange.Max {
		log.Printf("Number of arguments(%d) for command ***%s*** is not ok.\n", len(arguments), command)
		return "", nil
	}

	// Log command to console
	log.Printf("Parsing command: %s\n", command)

	return command, arguments
}

func getCommandRange(commandName string, commandsP *[]CommandStruct) (RangeStruct, bool) {
	for _, command := range *commandsP {
		if command.Name == commandName {
			return command.Range, true
		}
	}
	return RangeStruct{}, false
}

func getCommandFromAliases(s string, commandsP *[]CommandStruct) string {
	for _, command := range *commandsP {
		// Check Main command
		if command.Name == s {
			return command.Name
		}
		// Check Aliases
		for _, alias := range command.Aliases {
			if alias == s {
				return command.Name
			}
		}
	}
	return ""
}

func GetCommandHelpFromAliases(s string, commandsP *[]CommandStruct) string {
	for _, command := range *commandsP {
		// Check Main command
		if command.Name == s {
			return command.Help
		}
		// Check Aliases
		for _, alias := range command.Aliases {
			if alias == s {
				return command.Help
			}
		}
	}
	return ""
}

func SendLowLevel(targetChatId int64, message string, bot *tgbotapi.BotAPI) {
	//	log.Printf("Full Message Size: %d\n", len(message))
	for len(message) > MAX_MESSAGE_SIZE {
		// Warning! Beware of splitting runes!
		var corrector int = 0
		for !utf8.RuneStart(message[MAX_MESSAGE_SIZE-corrector]) {
			corrector += 1
		}

		msg := tgbotapi.NewMessage(targetChatId, message[:MAX_MESSAGE_SIZE-corrector])
		bot.Send(msg)
		message = message[MAX_MESSAGE_SIZE-corrector:]
		//		log.Printf("Rest Message Size: %d\n", len(message))
	}
	msg := tgbotapi.NewMessage(targetChatId, message)
	bot.Send(msg)
}

func SendLowLevelMarkDown(targetChatId int64, message string, bot *tgbotapi.BotAPI, parseMode string) {
	//	log.Printf("Full Message Size: %d\n", len(message))
	for len(message) > MAX_MESSAGE_SIZE {
		// Warning! Beware of splitting runes!
		var corrector int = 0
		for !utf8.RuneStart(message[MAX_MESSAGE_SIZE-corrector]) {
			corrector += 1
		}

		msg := tgbotapi.NewMessage(targetChatId, message[:MAX_MESSAGE_SIZE-corrector])
		// WARNING. Splitting using markdown! Could break markdown
		// For Example: *vas + ya*
		if parseMode != "" {
			msg.ParseMode = parseMode
		}
		bot.Send(msg)
		message = message[MAX_MESSAGE_SIZE-corrector:]
		//		log.Printf("Rest Message Size: %d\n", len(message))
	}
	msg := tgbotapi.NewMessage(targetChatId, message)
	if parseMode != "" {
		msg.ParseMode = parseMode
	}

	bot.Send(msg)
}

func SendLowLevelCallback(queryId string, callBackMessage string, bot *tgbotapi.BotAPI) {
	callbackMsg := tgbotapi.NewCallback(queryId, callBackMessage)
	bot.Send(callbackMsg)
}

func SendLowLevelWithKeyboard(
	targetChatId int64,
	message string,
	bot *tgbotapi.BotAPI,
	keyboard any,
	parseMode string,
) {

	//	log.Printf("Full Message Size: %d\n", len(message))
	for len(message) > MAX_MESSAGE_SIZE {
		// Warning! Beware of splitting runes!
		var corrector int = 0
		for !utf8.RuneStart(message[MAX_MESSAGE_SIZE-corrector]) {
			corrector += 1
		}

		msg := tgbotapi.NewMessage(targetChatId, message[:MAX_MESSAGE_SIZE-corrector])
		bot.Send(msg)
		message = message[MAX_MESSAGE_SIZE-corrector:]
		//		log.Printf("Rest Message Size: %d\n", len(message))
	}
	msg := tgbotapi.NewMessage(targetChatId, message)

	// Check keyboard has buttons inside
	switch v := keyboard.(type) {
	case tgbotapi.InlineKeyboardMarkup:
		if len(v.InlineKeyboard) > 0 && len(v.InlineKeyboard[0]) > 0 {
			msg.ReplyMarkup = v
		}
	case tgbotapi.ReplyKeyboardMarkup:
		if len(v.Keyboard) > 0 && len(v.Keyboard[0]) > 0 {
			msg.ReplyMarkup = v
		}
	case PersistentReplyKeyboard:
		if len(v.Keyboard) > 0 && len(v.Keyboard[0]) > 0 {
			msg.ReplyMarkup = v
		}
	default:
		log.Printf("UNKNOWN KEYBOARD INTERFACE: %v!!!", v)
	}

	if parseMode != "" {
		msg.ParseMode = parseMode
	}

	bot.Send(msg)
}

func SendLowLevelDelayed(targetChatId int64, message string, bot *tgbotapi.BotAPI, delay time.Duration) {
	go func() {
		time.Sleep(delay)
		SendLowLevel(targetChatId, message, bot)
	}()
}

func ReplyLowLevel(targetChatId int64, message string, bot *tgbotapi.BotAPI, replyToId int) []int {
	var result []int
	//	log.Printf("Full Message Size: %d\n", len(message))
	for len(message) > MAX_MESSAGE_SIZE {
		// Warning! Beware of splitting runes!
		var corrector int = 0
		for !utf8.RuneStart(message[MAX_MESSAGE_SIZE-corrector]) {
			corrector += 1
		}

		msg := tgbotapi.NewMessage(targetChatId, message[:MAX_MESSAGE_SIZE-corrector])
		msg.ReplyToMessageID = replyToId
		m, _ := bot.Send(msg)
		result = append(result, m.MessageID)
		message = message[MAX_MESSAGE_SIZE-corrector:]
		//		log.Printf("Rest Message Size: %d\n", len(message))
	}
	msg := tgbotapi.NewMessage(targetChatId, message)
	msg.ReplyToMessageID = replyToId
	m, _ := bot.Send(msg)
	result = append(result, m.MessageID)
	return result
}

func SendToGroup(message string, userList []int64, bot *tgbotapi.BotAPI) {
	for _, user := range userList {
		SendLowLevel(user, message, bot)
	}
}

func SendPictureUrl(chatId int64, link string, pictureName string, caption string, bot *tgbotapi.BotAPI) error {
	response, e := http.Get(link)
	if e != nil {
		log.Println("Error getting link during sendPictureUrl", e, e.Error())
		return errors.New("error getting link during sendPictureUrl")
	}
	defer response.Body.Close()

	var dst bytes.Buffer

	_, err := io.Copy(&dst, response.Body)
	if err != nil {
		log.Println("Error copying body to buffer in sendPictureUrl", err, err.Error())
		return errors.New("error copying body to buffer in sendPictureUrl")
	}

	photoFileBytes := tgbotapi.FileBytes{
		Name:  pictureName,
		Bytes: dst.Bytes(),
	}

	photoUpload := tgbotapi.NewPhoto(chatId, photoFileBytes)

	// Add caption
	if caption != "" {
		photoUpload.Caption = caption
	}

	_, err = bot.Send(photoUpload)
	if err != nil {
		return err
	}
	return nil
}

func WriteLog(update tgbotapi.Update) {
	if update.Message == nil {
		// Empty message
		log.Printf("Empty Update: %s\n", js.JsonAsString(update))
		return
	}

	receivedAt := update.Message.Time().Format(time.RFC3339)
	//entities := message.Message.Entities
	//log.Printf("Entities: %v\n", entities)
	//log.Printf("Entity type: %v\n", a)
	logMessage := receivedAt + " " + fmt.Sprintf("%d", update.Message.Chat.ID) + " " + update.Message.Text + "\n"

	// Always defined ID + FirstName
	path := fmt.Sprintf("%d", update.Message.From.ID) + "_"

	if update.Message.From.FirstName != "" {
		path += update.Message.From.FirstName
	}
	if update.Message.From.LastName != "" {
		path += update.Message.From.LastName
	}
	if update.Message.From.UserName != "" {
		path += update.Message.From.UserName
	}

	if _, err := os.Stat("users"); os.IsNotExist(err) {
		os.Mkdir("users", os.ModePerm)
	}

	file, err := os.OpenFile("users/"+path+".log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	cl.ChkFatal(err)
	defer file.Close()

	_, err = file.Write([]byte(logMessage))
	cl.ChkFatal(err)
}

// SendPictureFile - send picture
func SendPictureFile(chatId int64, filename string, pictureName string, bot *tgbotapi.BotAPI) {
	photoBytes, err := os.ReadFile(filename)
	if err != nil {
		cl.ChkNonFatal(err)
	}
	photoFileBytes := tgbotapi.FileBytes{
		Name:  pictureName,
		Bytes: photoBytes,
	}

	photoUpload := tgbotapi.NewPhoto(chatId, photoFileBytes)
	bot.Send(photoUpload)
}

// SendVideoFile - Send video
func SendVideoFile(chatId int64, filename string, videoCaption string, bot *tgbotapi.BotAPI) {
	videoBytes, err := os.ReadFile(filename)
	if err != nil {
		cl.ChkNonFatal(err)
	}
	videoFileBytes := tgbotapi.FileBytes{
		Name:  videoCaption,
		Bytes: videoBytes,
	}

	videoUpload := tgbotapi.NewVideo(chatId, videoFileBytes)
	bot.Send(videoUpload)
}

func readBytes(filename string) tgbotapi.FileBytes {
	fileBytes, err := os.ReadFile(filename)
	cl.ChkNonFatal(err)

	tgFileBytes := tgbotapi.FileBytes{
		Name:  "",
		Bytes: fileBytes,
	}
	return tgFileBytes
}

// SendMediaFiles - Send media files in group
func SendMediaFiles(bot *tgbotapi.BotAPI, chatId int64, mediaType string, filenames []string) {
	var result []interface{}

	if mediaType == "audio" {
		// Send by MAXIMUM_TRACK_IN_PLAYLIST_SIZE
		for len(filenames) > MAXIMUM_TRACK_IN_PLAYLIST_SIZE {
			tmp_filenames := filenames[:MAXIMUM_TRACK_IN_PLAYLIST_SIZE]
			filenames = filenames[MAXIMUM_TRACK_IN_PLAYLIST_SIZE:]
			for _, filename := range tmp_filenames {
				bytes := readBytes(filename)
				audio := tgbotapi.NewInputMediaAudio(bytes)

				// Change default performer and title(as needed cp1251 -> UTF8)
				audio.Performer, audio.Title = ReadTag(filename)

				result = append(result, audio)
			}
			mediaGroup := tgbotapi.NewMediaGroup(chatId, result)
			bot.Send(mediaGroup)
			result = nil
		}
		// Send rest
		for _, filename := range filenames {
			bytes := readBytes(filename)
			audio := tgbotapi.NewInputMediaAudio(bytes)

			// Change default performer and title(as needed cp1251 -> UTF8)
			audio.Performer, audio.Title = ReadTag(filename)

			result = append(result, audio)
		}
		mediaGroup := tgbotapi.NewMediaGroup(chatId, result)
		bot.Send(mediaGroup)
	}
}

// SendByteArrayFile - Send Byte array to file
func SendByteArrayFile(chatId int64, byteArray []byte, filename string, caption string, bot *tgbotapi.BotAPI) {
	// Creating filename and payload
	fileInterface := tgbotapi.FileBytes{
		Name:  filename,
		Bytes: byteArray,
	}

	// Sending answer
	docUpload := tgbotapi.NewDocument(chatId, fileInterface)

	// Add caption
	if caption != "" {
		docUpload.Caption = caption
	}

	bot.Send(docUpload)
}

// SendFileName - Send filename
func SendFileName(chatId int64, filename string, caption string, bot *tgbotapi.BotAPI) {
	fileBytes, err := os.ReadFile(filename)
	if err != nil {
		cl.ChkNonFatal(err)
	}

	// Creating filename and payload
	fileInterface := tgbotapi.FileBytes{
		Name:  filename,
		Bytes: fileBytes,
	}

	// Sending answer
	docUpload := tgbotapi.NewDocument(chatId, fileInterface)

	// Add caption
	if caption != "" {
		docUpload.Caption = caption
	}

	bot.Send(docUpload)
}

// BotInitialize - initialize new bot
func BotInitialize(config BotConfig) (*tgbotapi.BotAPI, tgbotapi.UpdatesChannel) {

	bot, err := tgbotapi.NewBotAPI(config.Token)
	cl.ChkFatal(err)

	//bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Old style init webHook
	// _, err = bot.SetWebhook(tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, config.Certificate))
	// New Style init webHook
	webHook, _ := tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, tgbotapi.FilePath(config.Certificate))

	// Add allowed updates
	// For default behavior
	// your bot will receive updates like message, edited_message, channel_post, edited_channel_post, inline_query, chosen_inline_result, callback_query, shipping_query, pre_checkout_query, poll, poll_answer, my_chat_member, and chat_join_request. The only update type excluded by default is chat_member.
	webHook.AllowedUpdates = []string{}
	// webHook.AllowedUpdates = []string{"message_reaction", "message_reaction_count", "chat_member"}

	_, err = bot.Request(webHook)
	if err != nil {
		switch err.(type) {
		case *tgbotapi.Error:
			// Try one more time
			log.Printf("Internal server error, trying one more time...\n")
			_, err = bot.Request(webHook)
		default:
			cl.ChkFatal(err)
		}
	}

	cl.ChkFatal(err)
	updates := bot.ListenForWebhook("/" + bot.Token)
	go http.ListenAndServeTLS(config.ListenHost+":"+fmt.Sprintf("%d", config.Port), config.Certificate, config.Key, nil)

	return bot, updates
}

// BotInitializeCustomUpdates - initialize new bot
func BotInitializeCustomUpdates(config BotConfig, customUpdates []string) (*tgbotapi.BotAPI, tgbotapi.UpdatesChannel) {

	bot, err := tgbotapi.NewBotAPI(config.Token)
	cl.ChkFatal(err)

	//bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Old style init webHook
	// _, err = bot.SetWebhook(tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, config.Certificate))
	// New Style init webHook
	webHook, _ := tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, tgbotapi.FilePath(config.Certificate))

	// Add allowed updates
	// For default behavior
	// your bot will receive updates like message, edited_message, channel_post, edited_channel_post, inline_query, chosen_inline_result, callback_query, shipping_query, pre_checkout_query, poll, poll_answer, my_chat_member, and chat_join_request. The only update type excluded by default is chat_member.
	webHook.AllowedUpdates = customUpdates

	_, err = bot.Request(webHook)
	if err != nil {
		switch err.(type) {
		case *tgbotapi.Error:
			// Try one more time
			log.Printf("Internal server error, trying one more time...\n")
			_, err = bot.Request(webHook)
		default:
			cl.ChkFatal(err)
		}
	}

	cl.ChkFatal(err)
	updates := bot.ListenForWebhook("/" + bot.Token)
	go http.ListenAndServeTLS(config.ListenHost+":"+fmt.Sprintf("%d", config.Port), config.Certificate, config.Key, nil)

	return bot, updates
}

// BotInitializePoll - initialize new bot with polls
func BotInitializePoll(config BotConfig, customUpdates []string) (*tgbotapi.BotAPI, tgbotapi.UpdatesChannel) {

	bot, err := tgbotapi.NewBotAPI(config.Token)
	cl.ChkFatal(err)

	//bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Dropping old webhook
	BotDropWebhook(bot)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	u.AllowedUpdates = customUpdates
	updates := bot.GetUpdatesChan(u)

	return bot, updates
}

func BotDropWebhook(bot *tgbotapi.BotAPI) {
	// 1. Create a webhook deletion request config
	// DropPendingUpdates = true clears the backlog of old messages
	// so your bot doesn't crash from a flood of past events.
	delWebhookConfig := tgbotapi.DeleteWebhookConfig{
		DropPendingUpdates: true,
	}

	// 2. Execute the request to Telegram API
	log.Println("Removing active webhook configuration...")
	_, err := bot.Request(delWebhookConfig)
	if err != nil {
		log.Printf("Failed to delete webhook: %v\n", err)
	} else {
		log.Println("Webhook deleted successfully!")
	}
}

// BotInitializeChannel - initialize new bot for channel
func BotInitializeChannel(config BotConfig) (*tgbotapi.BotAPI, tgbotapi.UpdatesChannel) {

	bot, err := tgbotapi.NewBotAPI(config.Token)
	cl.ChkFatal(err)

	//bot.Debug = true

	log.Printf("Authorized on account %s (with chat_member)", bot.Self.UserName)

	// Old style init webHook
	// _, err = bot.SetWebhook(tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, config.Certificate))
	// New Style init webHook
	webHook, _ := tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, tgbotapi.FilePath(config.Certificate))

	// Add allowed updates
	// For default behavior
	webHook.AllowedUpdates = []string{"chat_member", "message"}

	_, err = bot.Request(webHook)
	if err != nil {
		switch err.(type) {
		case *tgbotapi.Error:
			// Try one more time
			log.Printf("Internal server error, trying one more time...\n")
			_, err = bot.Request(webHook)
		default:
			cl.ChkFatal(err)
		}
	}

	cl.ChkFatal(err)
	updates := bot.ListenForWebhook("/" + bot.Token)
	go http.ListenAndServeTLS(config.ListenHost+":"+fmt.Sprintf("%d", config.Port), config.Certificate, config.Key, nil)

	return bot, updates
}

// BotInitializeChannelWithCallbacks - initialize new bot for channel with callbacks
func BotInitializeChannelWithCallbacks(config BotConfig) (*tgbotapi.BotAPI, tgbotapi.UpdatesChannel) {

	bot, err := tgbotapi.NewBotAPI(config.Token)
	cl.ChkFatal(err)

	//bot.Debug = true

	log.Printf("Authorized on account %s (with chat_member)", bot.Self.UserName)

	// Old style init webHook
	// _, err = bot.SetWebhook(tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, config.Certificate))
	// New Style init webHook
	webHook, _ := tgbotapi.NewWebhookWithCert("https://"+config.Host+":"+fmt.Sprintf("%d", config.Port)+"/"+bot.Token, tgbotapi.FilePath(config.Certificate))

	// Add allowed updates
	// For default behavior
	webHook.AllowedUpdates = []string{"chat_member", "message", "callback_query"}

	_, err = bot.Request(webHook)
	if err != nil {
		switch err.(type) {
		case *tgbotapi.Error:
			// Try one more time
			log.Printf("Internal server error, trying one more time...\n")
			_, err = bot.Request(webHook)
		default:
			cl.ChkFatal(err)
		}
	}

	cl.ChkFatal(err)
	updates := bot.ListenForWebhook("/" + bot.Token)
	go http.ListenAndServeTLS(config.ListenHost+":"+fmt.Sprintf("%d", config.Port), config.Certificate, config.Key, nil)

	return bot, updates
}
