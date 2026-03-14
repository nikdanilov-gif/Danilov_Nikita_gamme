package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Item struct {
	Type    string
	Name    string
	Attack  int
	Defence int
	PlusHP  int
}

type Player struct {
	Name      string
	HP        int
	MaxHP     int
	Strength  int
	hit       string
	block     string
	Inventory []Item
	Equipment []Item
	Caps      int
	Level     int
	XP        int
	Radiation int
}

type Enemy struct {
	Name     string
	HP       int
	Strength int
	hit      string
	block    string
	Item     Item
	Caps     int
}

type GameState struct {
	Player1     Player
	Player2     Player
	CurrentTurn int
	GameActive  bool
}

type Character interface {
	Hit() string
	Block() string
}

func (p *Player) Hit() string {
	return p.hit
}

func (p *Player) Block() string {
	return p.block
}

func (e *Enemy) Hit() string {
	return e.hit
}

func (e *Enemy) Block() string {
	return e.block
}

var allGameItems []Item

func init() {
	rand.Seed(time.Now().UnixNano())
	allGameItems = createItems()
}


func createItems() []Item {
	weapons := []Item{
		{Type: "weapon", Name: "Ржавый нож", Attack: 3, Defence: 0, PlusHP: 0},
		{Type: "weapon", Name: "Пистолет", Attack: 5, Defence: 0, PlusHP: 0},
		{Type: "weapon", Name: "Дробовик", Attack: 8, Defence: 0, PlusHP: 0},
		{Type: "weapon", Name: "Автомат", Attack: 12, Defence: 0, PlusHP: 0},
		{Type: "weapon", Name: "Снайперская винтовка", Attack: 15, Defence: 0, PlusHP: 0},
	}

	armors := []Item{
		{Type: "armor", Name: "Кожаная куртка", Attack: 0, Defence: 2, PlusHP: 0},
		{Type: "armor", Name: "Бронежилет", Attack: 0, Defence: 5, PlusHP: 0},
		{Type: "armor", Name: "Каска", Attack: 0, Defence: 3, PlusHP: 0},
		{Type: "armor", Name: "Тяжелая броня", Attack: 0, Defence: 10, PlusHP: 0},
		{Type: "armor", Name: "Щит", Attack: 0, Defence: 7, PlusHP: 0},
	}

	usable := []Item{
		{Type: "heal", Name: "Аптечка", Attack: 0, Defence: 0, PlusHP: 20},
		{Type: "heal", Name: "Стимулятор", Attack: 0, Defence: 0, PlusHP: 35},
		{Type: "heal", Name: "Бинты", Attack: 0, Defence: 0, PlusHP: 15},
		{Type: "heal", Name: "Антибиотики", Attack: 0, Defence: 0, PlusHP: 25},
		{Type: "heal", Name: "Медикаменты", Attack: 0, Defence: 0, PlusHP: 40},
		{Type: "heal", Name: "Рад-Х", Attack: 0, Defence: 0, PlusHP: 0},
	}

	var items []Item
	items = append(items, weapons...)
	items = append(items, armors...)
	items = append(items, usable...)
	return items
}

func (p *Player) TakeOff(index int) {
	if index < 0 || index >= len(p.Equipment) {
		fmt.Println("Неверный индекс")
		return
	}

	item := p.Equipment[index]
	p.Inventory = append(p.Inventory, item)
	p.Equipment = append(p.Equipment[:index], p.Equipment[index+1:]...)
	fmt.Printf("Снято: %s\n", item.Name)
}

func (p *Player) Equip(index int) {
	if index < 0 || index >= len(p.Inventory) {
		fmt.Println("Неверный индекс")
		return
	}

	item := p.Inventory[index]

	if item.Type == "heal" {
		if item.Name == "Рад-Х" {
			p.Radiation -= 20
			if p.Radiation < 0 {
				p.Radiation = 0
			}
			fmt.Printf("Использовано: %s, радиация снижена до %d\n", item.Name, p.Radiation)
		} else {
			p.HP += item.PlusHP
			if p.HP > p.MaxHP {
				p.HP = p.MaxHP
			}
			fmt.Printf("Использовано: %s, восстановлено %d HP\n", item.Name, item.PlusHP)
		}
		p.Inventory = append(p.Inventory[:index], p.Inventory[index+1:]...)
		return
	}

	for _, equipped := range p.Equipment {
		if equipped.Type == item.Type {
			fmt.Println("Уже надет предмет такого типа!")
			return
		}
	}

	p.Equipment = append(p.Equipment, item)
	p.Inventory = append(p.Inventory[:index], p.Inventory[index+1:]...)
	fmt.Printf("Надето: %s\n", item.Name)
}

func (p *Player) ShowInventory() {
	fmt.Println("\n=== ИНВЕНТАРЬ ===")
	fmt.Printf("Крышки: %d | Уровень: %d XP: %d\n", p.Caps, p.Level, p.XP)
	fmt.Printf("HP: %d/%d | Радиация: %d\n", p.HP, p.MaxHP, p.Radiation)
	fmt.Println("-------------------")

	if len(p.Inventory) == 0 {
		fmt.Println("Инвентарь пуст")
	} else {
		fmt.Println("Предметы:")
		for i, item := range p.Inventory {
			if item.Type == "weapon" {
				fmt.Printf("%d. %s (оружие, атк:%d)\n", i, item.Name, item.Attack)
			} else if item.Type == "armor" {
				fmt.Printf("%d. %s (броня, защ:%d)\n", i, item.Name, item.Defence)
			} else if item.Type == "heal" {
				if item.Name == "Рад-Х" {
					fmt.Printf("%d. %s (лечение: снижает радиацию)\n", i, item.Name)
				} else {
					fmt.Printf("%d. %s (лечение: +%d HP)\n", i, item.Name, item.PlusHP)
				}
			}
		}
	}

	fmt.Println("\n=== ЭКИПИРОВАНО ===")
	if len(p.Equipment) == 0 {
		fmt.Println("Ничего не надето")
	} else {
		for i, item := range p.Equipment {
			if item.Type == "weapon" {
				fmt.Printf("%d. %s (оружие, атк:%d)\n", i, item.Name, item.Attack)
			} else if item.Type == "armor" {
				fmt.Printf("%d. %s (броня, защ:%d)\n", i, item.Name, item.Defence)
			}
		}
	}
}

func calculateDamage(baseDamage int, equipment []Item) int {
	dmg := baseDamage
	for _, item := range equipment {
		dmg += item.Attack
	}
	return dmg
}

func calculateDefence(equipment []Item) int {
	def := 0
	for _, item := range equipment {
		def += item.Defence
	}
	return def
}

func fightPlayerVsEnemy(player *Player, enemy *Enemy) bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("\n=== БОЙ: %s VS %s ===\n", player.Name, enemy.Name)
	enemyMaxHP := enemy.HP

	for player.HP > 0 && enemy.HP > 0 {
		fmt.Printf("\n%s HP: %d/%d | %s HP: %d/%d\n",
			player.Name, player.HP, player.MaxHP,
			enemy.Name, enemy.HP, enemyMaxHP)

		fmt.Println("\nДействие:")
		fmt.Println("1. Атаковать")
		fmt.Println("2. Инвентарь")
		fmt.Print("Выбор: ")

		action, _ := reader.ReadString('\n')
		action = strings.TrimSpace(action)

		if action == "2" {
			player.ShowInventory()
			fmt.Print("Использовать предмет (индекс) или -1: ")
			idxStr, _ := reader.ReadString('\n')
			idxStr = strings.TrimSpace(idxStr)
			idx, _ := strconv.Atoi(idxStr)
			if idx >= 0 {
				player.Equip(idx)
			}
			continue
		}

		fmt.Print("Куда бить? (голова/корпус/ноги): ")
		hit, _ := reader.ReadString('\n')
		hit = strings.TrimSpace(hit)

		fmt.Print("Что защищать? (голова/корпус/ноги): ")
		block, _ := reader.ReadString('\n')
		block = strings.TrimSpace(block)

		player.hit = hit
		player.block = block

		parts := []string{"голова", "корпус", "ноги"}
		enemy.hit = parts[rand.Intn(3)]
		enemy.block = parts[rand.Intn(3)]

		fmt.Printf("Противник бьет в %s и защищает %s\n", enemy.hit, enemy.block)

		playerDamage := calculateDamage(player.Strength, player.Equipment)

		if player.hit != enemy.block {
			enemy.HP -= playerDamage
			fmt.Printf("Вы нанесли %d урона!\n", playerDamage)
		} else {
			fmt.Println("Противник заблокировал удар!")
		}

		if enemy.HP <= 0 {
			fmt.Println("\nПротивник повержен!")
			break
		}

		enemyDamage := enemy.Strength
		if enemy.hit != player.block {
			damageToPlayer := enemyDamage - calculateDefence(player.Equipment)
			if damageToPlayer < 2 {
				damageToPlayer = 2
			}
			player.HP -= damageToPlayer
			fmt.Printf("Противник нанес %d урона!\n", damageToPlayer)
		} else {
			fmt.Println("Вы заблокировали удар!")
		}
	}

	if player.HP <= 0 {
		fmt.Println("\nВы погибли...")
		return false
	}

	fmt.Printf("\nПОБЕДА! +%d опыта\n", enemy.HP/2)
	player.XP += enemy.HP / 2

	if enemy.Caps > 0 {
		player.Caps += enemy.Caps
		fmt.Printf("Получено %d крышек\n", enemy.Caps)
	}

	if enemy.Item.Name != "" {
		fmt.Printf("Получен трофей: %s\n", enemy.Item.Name)
		player.Inventory = append(player.Inventory, enemy.Item)
	}

	if player.XP >= player.Level*30 {
		player.Level++
		player.MaxHP += 10
		player.HP = player.MaxHP
		player.Strength += 2
		fmt.Printf("\nУРОВЕНЬ ПОВЫШЕН! Теперь уровень %d\n", player.Level)
	}

	return true
}

func pvpLocalMode() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n=== РЕЖИМ PvP ===")

	players := make([]Player, 2)

	for i := 0; i < 2; i++ {
		fmt.Printf("\nИгрок %d, введите имя: ", i+1)
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)
		
		if name == "" {
			name = fmt.Sprintf("Игрок%d", i+1)
		}

		players[i] = Player{
			Name:      name,
			HP:        100,
			MaxHP:     100,
			Strength:  10,
			Inventory: []Item{},
			Equipment: []Item{},
			Caps:      0,
			Level:     1,
			XP:        0,
			Radiation: 0,
		}

		players[i].Inventory = append(players[i].Inventory,
			Item{Type: "weapon", Name: "Пистолет", Attack: 5, Defence: 0, PlusHP: 0})
		players[i].Inventory = append(players[i].Inventory,
			Item{Type: "heal", Name: "Аптечка", Attack: 0, Defence: 0, PlusHP: 20})
	}

	currentPlayer := 0
	turn := 1
	running := true

	for running && players[0].HP > 0 && players[1].HP > 0 {
		fmt.Printf("\n=== РАУНД %d ===\n", turn)
		fmt.Printf("%s HP: %d/%d | %s HP: %d/%d\n",
			players[0].Name, players[0].HP, players[0].MaxHP,
			players[1].Name, players[1].HP, players[1].MaxHP)

		attacker := &players[currentPlayer]
		defender := &players[1-currentPlayer]

		fmt.Printf("\nХОД ИГРОКА: %s\n", attacker.Name)
		fmt.Println("1. Атаковать")
		fmt.Println("2. Инвентарь")
		fmt.Println("0. Выйти из игры")
		fmt.Print("Выбор: ")

		action, _ := reader.ReadString('\n')
		action = strings.TrimSpace(action)
		
		if action == "0" {
			fmt.Println("\nИгра прервана. Победитель не определен.")
			running = false
			break
		}

		if action == "2" {
			attacker.ShowInventory()
			fmt.Print("Использовать предмет (индекс) или -1: ")
			idxStr, _ := reader.ReadString('\n')
			idxStr = strings.TrimSpace(idxStr)
			idx, _ := strconv.Atoi(idxStr)
			if idx >= 0 {
				attacker.Equip(idx)
			}
			continue
		}

		fmt.Print("Куда бить? (голова/корпус/ноги): ")
		hit, _ := reader.ReadString('\n')
		hit = strings.TrimSpace(hit)

		fmt.Print("Что защищать? (голова/корпус/ноги): ")
		block, _ := reader.ReadString('\n')
		block = strings.TrimSpace(block)

		attacker.hit = hit
		attacker.block = block

		fmt.Println("\nПередайте управление другому игроку и нажмите Enter...")
		reader.ReadString('\n')

		fmt.Printf("\nХОД ИГРОКА: %s (ЗАЩИТА)\n", defender.Name)
		fmt.Print("Что защищать? (голова/корпус/ноги): ")
		defBlock, _ := reader.ReadString('\n')
		defBlock = strings.TrimSpace(defBlock)

		defender.block = defBlock

		damage := calculateDamage(attacker.Strength, attacker.Equipment)

		if attacker.hit != defender.block {
			defence := calculateDefence(defender.Equipment)
			finalDamage := damage - defence
			if finalDamage < 3 {
				finalDamage = 3
			}
			defender.HP -= finalDamage
			fmt.Printf("%s наносит %d урона %s!\n", attacker.Name, finalDamage, defender.Name)
		} else {
			fmt.Printf("%s блокирует атаку!\n", defender.Name)
		}

		currentPlayer = 1 - currentPlayer
		turn++

		fmt.Println("\nНажмите Enter...")
		reader.ReadString('\n')
	}

	fmt.Println("\n=== БИТВА ОКОНЧЕНА ===")
	if running {
		if players[0].HP <= 0 {
			fmt.Printf("ПОБЕДИТЕЛЬ: %s\n", players[1].Name)
		} else {
			fmt.Printf("ПОБЕДИТЕЛЬ: %s\n", players[0].Name)
		}
	}
}

func showPrologue() {
	fmt.Println("\n=== ПРОЛОГ ===")
	fmt.Println("23 октября 2077 года. Великая война уничтожила мир.")
	time.Sleep(1 * time.Second)
	fmt.Println("Вы - житель Убежища 13. Система жизнеобеспечения вышла из строя.")
	time.Sleep(1 * time.Second)
	fmt.Println("Начальник убежища приказывает вам выйти наружу и найти запчасти.")
	time.Sleep(1 * time.Second)
	fmt.Println("Пустоши ждут... Война никогда не меняется.")
}

func showEpilogue(player Player) {
	fmt.Println("\n=== ЭПИЛОГ ===")
	fmt.Println("Вы возвращаетесь в Убежище 13 с запчастями.")
	time.Sleep(1 * time.Second)
	fmt.Println("Система жизнеобеспечения восстановлена.")
	time.Sleep(1 * time.Second)
	fmt.Println("Но вы уже не можете остаться в убежище. Пустошь зовет...")
	time.Sleep(1 * time.Second)
	fmt.Printf("\nИТОГИ: Уровень %d, крышек %d, предметов %d\n",
		player.Level, player.Caps, len(player.Inventory)+len(player.Equipment))
}

func chatServer() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n=== ЧАТ-СЕРВЕР ===")
	fmt.Print("Введите порт (например 8090): ")
	port, _ := reader.ReadString('\n')
	port = strings.TrimSpace(port)

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer listener.Close()

	fmt.Printf("Сервер запущен на порту %s\n", port)

	messages := make(chan string, 10)
	clients := make(map[net.Conn]bool)

	go func() {
		for msg := range messages {
			fmt.Println(msg)
		}
	}()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				continue
			}
			clients[conn] = true
			fmt.Println("Новый клиент подключился")
			go handleChatClient(conn, messages, clients)
		}
	}()

	fmt.Println("Введите сообщения (пустая строка для выхода):")
	for {
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "" {
			break
		}
		messages <- "Сервер: " + text
		for client := range clients {
			client.Write([]byte("Сервер: " + text + "\n"))
		}
	}
}

func handleChatClient(conn net.Conn, messages chan string, clients map[net.Conn]bool) {
	defer conn.Close()
	defer delete(clients, conn)

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		msg = strings.TrimSpace(msg)
		if msg != "" {
			messages <- "Клиент: " + msg
			for client := range clients {
				if client != conn {
					client.Write([]byte("Клиент: " + msg + "\n"))
				}
			}
		}
	}
}

func chatClient() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n=== ЧАТ-КЛИЕНТ ===")
	fmt.Print("Введите адрес сервера (например localhost:8090): ")
	address, _ := reader.ReadString('\n')
	address = strings.TrimSpace(address)

	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Подключено к серверу. Введите 'exit' для выхода")

	messages := make(chan string, 5)

	go func() {
		for msg := range messages {
			fmt.Println(msg)
		}
	}()

	go func() {
		reader := bufio.NewReader(conn)
		for {
			msg, err := reader.ReadString('\n')
			if err != nil {
				close(messages)
				return
			}
			messages <- strings.TrimSpace(msg)
		}
	}()

	for {
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "exit" {
			break
		}
		conn.Write([]byte(text + "\n"))
	}
}

func gameServer() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n=== СЕТЕВОЙ РЕЖИМ (СЕРВЕР) ===")
	fmt.Print("Введите порт (например 8090): ")
	port, _ := reader.ReadString('\n')
	port = strings.TrimSpace(port)

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer listener.Close()

	fmt.Printf("Сервер запущен на порту %s. Ожидание клиента...\n", port)

	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Клиент подключился!")

	fmt.Println("\nСоздание персонажа (сервер):")
	fmt.Print("Имя: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	player := Player{
		Name:      name,
		HP:        120,
		MaxHP:     120,
		Strength:  12,
		Inventory: []Item{},
		Equipment: []Item{},
	}

	player.Inventory = append(player.Inventory,
		Item{Type: "weapon", Name: "Автомат", Attack: 10, Defence: 0, PlusHP: 0})
	player.Inventory = append(player.Inventory,
		Item{Type: "heal", Name: "Аптечка", Attack: 0, Defence: 0, PlusHP: 25})

	encoder := gob.NewEncoder(conn)
	encoder.Encode(player)

	var enemyPlayer Player
	decoder := gob.NewDecoder(conn)
	decoder.Decode(&enemyPlayer)

	fmt.Printf("\nПротивник: %s (HP: %d)\n", enemyPlayer.Name, enemyPlayer.MaxHP)
	fmt.Println("Бой начинается!")

	networkFight(&player, &enemyPlayer, conn, true)
}

func gameClient() {
	
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\n=== СЕТЕВОЙ РЕЖИМ (КЛИЕНТ) ===")
	fmt.Print("Введите адрес сервера (например localhost:8090): ")
	address, _ := reader.ReadString('\n')
	address = strings.TrimSpace(address)

	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Подключено к серверу!")

	var serverPlayer Player
	decoder := gob.NewDecoder(conn)
	decoder.Decode(&serverPlayer)

	fmt.Printf("\nПротивник: %s (HP: %d)\n", serverPlayer.Name, serverPlayer.MaxHP)

	fmt.Println("\nСоздание персонажа (клиент):")
	fmt.Print("Имя: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	player := Player{
		Name:      name,
		HP:        100,
		MaxHP:     100,
		Strength:  10,
		Inventory: []Item{},
		Equipment: []Item{},
	}

	player.Inventory = append(player.Inventory,
		Item{Type: "weapon", Name: "Пистолет", Attack: 6, Defence: 0, PlusHP: 0})
	player.Inventory = append(player.Inventory,
		Item{Type: "heal", Name: "Аптечка", Attack: 0, Defence: 0, PlusHP: 20})

	encoder := gob.NewEncoder(conn)
	encoder.Encode(player)

	fmt.Println("Бой начинается!")

	networkFight(&player, &serverPlayer, conn, false)
}

func networkFight(player *Player, enemy *Player, conn net.Conn, isServer bool) {
	reader := bufio.NewReader(os.Stdin)
	encoder := gob.NewEncoder(conn)
	decoder := gob.NewDecoder(conn)

	turn := 1

	for player.HP > 0 && enemy.HP > 0 {
		fmt.Printf("\n=== РАУНД %d ===\n", turn)
		fmt.Printf("Ваше HP: %d/%d\n", player.HP, player.MaxHP)

		myTurn := false
		if isServer && turn%2 == 1 {
			myTurn = true
		} else if !isServer && turn%2 == 0 {
			myTurn = true
		}

		if myTurn {
			fmt.Println("\nВАШ ХОД")
			fmt.Println("1. Атаковать")
			fmt.Println("2. Инвентарь")
			fmt.Print("Выбор: ")

			action, _ := reader.ReadString('\n')
			action = strings.TrimSpace(action)

			if action == "2" {
				player.ShowInventory()
				fmt.Print("Использовать предмет (индекс) или -1: ")
				idxStr, _ := reader.ReadString('\n')
				idxStr = strings.TrimSpace(idxStr)
				idx, _ := strconv.Atoi(idxStr)
				if idx >= 0 {
					player.Equip(idx)
				}
				continue
			}

			fmt.Print("Куда бить? (голова/корпус/ноги): ")
			hit, _ := reader.ReadString('\n')
			hit = strings.TrimSpace(hit)

			fmt.Print("Что защищать? (голова/корпус/ноги): ")
			block, _ := reader.ReadString('\n')
			block = strings.TrimSpace(block)

			player.hit = hit
			player.block = block

			encoder.Encode(player.hit)
			encoder.Encode(player.block)

			var damage int
			var enemyHP int
			decoder.Decode(&damage)
			decoder.Decode(&enemyHP)

			if damage > 0 {
				fmt.Printf("Вы нанесли %d урона!\n", damage)
			} else {
				fmt.Println("Противник заблокировал удар!")
			}

			enemy.HP = enemyHP
		} else {
			fmt.Println("\nХОД ПРОТИВНИКА...")

			var enemyHit, enemyBlock string
			decoder.Decode(&enemyHit)
			decoder.Decode(&enemyBlock)

			fmt.Printf("Противник бьет в %s\n", enemyHit)

			fmt.Print("Что защищать? (голова/корпус/ноги): ")
			block, _ := reader.ReadString('\n')
			block = strings.TrimSpace(block)

			player.block = block

			damage := 0
			if enemyHit != player.block {
				damage = 15 - calculateDefence(player.Equipment)
				if damage < 3 {
					damage = 3
				}
				player.HP -= damage
				fmt.Printf("Вы получили %d урона!\n", damage)
			} else {
				fmt.Println("Вы заблокировали удар!")
			}

			encoder.Encode(damage)
			encoder.Encode(player.HP)
		}

		turn++
		fmt.Println("\nНажмите Enter...")
		reader.ReadString('\n')
	}

	if player.HP <= 0 {
		fmt.Println("\nВЫ ПРОИГРАЛИ!")
	} else {
		fmt.Println("\nВЫ ПОБЕДИЛИ!")
	}
}

func singlePlayerCampaign() {
	reader := bufio.NewReader(os.Stdin)

	showPrologue()
	fmt.Println("\nНажмите Enter...")
	reader.ReadString('\n')

	player := Player{
		Name:      "Выживший",
		HP:        100,
		MaxHP:     100,
		Strength:  8,
		Inventory: []Item{},
		Equipment: []Item{},
		Caps:      100,
		Level:     1,
		XP:        0,
		Radiation: 0,
	}

	player.Inventory = append(player.Inventory,
		Item{Type: "weapon", Name: "Ржавый нож", Attack: 3, Defence: 0, PlusHP: 0})
	player.Inventory = append(player.Inventory,
		Item{Type: "heal", Name: "Бинты", Attack: 0, Defence: 0, PlusHP: 15})

	enemies := []Enemy{
		{Name: "Рад-таракан", HP: 25, Strength: 3,
			Item: Item{Type: "heal", Name: "Бинты", Attack: 0, Defence: 0, PlusHP: 15}, Caps: 5},
		{Name: "Бродяга", HP: 40, Strength: 5,
			Item: Item{Type: "weapon", Name: "Пистолет", Attack: 5, Defence: 0, PlusHP: 0}, Caps: 15},
		{Name: "Мутант", HP: 60, Strength: 8,
			Item: Item{Type: "armor", Name: "Кожаная куртка", Attack: 0, Defence: 2, PlusHP: 0}, Caps: 25},
		{Name: "Рейдер", HP: 55, Strength: 7,
			Item: Item{Type: "heal", Name: "Стимулятор", Attack: 0, Defence: 0, PlusHP: 30}, Caps: 20},
		{Name: "Солдат Анклава", HP: 80, Strength: 10,
			Item: Item{Type: "weapon", Name: "Автомат", Attack: 10, Defence: 0, PlusHP: 0}, Caps: 40},
		{Name: "Смертокоготь", HP: 120, Strength: 15,
			Item: Item{Type: "armor", Name: "Тяжелая броня", Attack: 0, Defence: 8, PlusHP: 0}, Caps: 60},
	}

	for i, enemy := range enemies {
		fmt.Printf("\n=== БОЙ %d ===\n", i+1)

		for {
			fmt.Println("\n1. Атаковать")
			fmt.Println("2. Инвентарь")
			fmt.Print("Выбор: ")

			action, _ := reader.ReadString('\n')
			action = strings.TrimSpace(action)

			if action == "1" {
				break
			} else if action == "2" {
				player.ShowInventory()
				fmt.Print("Использовать предмет (индекс) или -1: ")
				idxStr, _ := reader.ReadString('\n')
				idxStr = strings.TrimSpace(idxStr)
				idx, _ := strconv.Atoi(idxStr)
				if idx >= 0 {
					player.Equip(idx)
				}
			}
		}

		if !fightPlayerVsEnemy(&player, &enemy) {
			fmt.Println("\nИГРА ОКОНЧЕНА")
			return
		}

		if i == 2 {
			fmt.Println("\nВы находите убежище и отдыхаете. HP восстановлено.")
			player.HP = player.MaxHP
		}
	}

	showEpilogue(player)
}

func main() {
	for {
		fmt.Println("\n========================================")
		fmt.Println("            FALLOUT: ПУСТОШИ")
		fmt.Println("========================================")
		fmt.Println("1. Одиночная кампания")
		fmt.Println("2. PvP")
		fmt.Println("3. Чат-сервер (ПР9)")
		fmt.Println("4. Чат-клиент (ПР9)")
		fmt.Println("5. Сетевой бой - сервер (ПР10)")
		fmt.Println("6. Сетевой бой - клиент (ПР10)")
		fmt.Println("0. Выход")
		fmt.Print("Выбор: ")

		reader := bufio.NewReader(os.Stdin)
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			singlePlayerCampaign()
		case "2":
			pvpLocalMode()
		case "3":
			chatServer()
		case "4":
			chatClient()
		case "5":
			gameServer()
		case "6":
			gameClient()
		case "0":
			fmt.Println("Пока!")
			return
		default:
			fmt.Println("Неверный выбор")
		}
	}
}