package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/masterzen/winrm"
)

type Server struct {
	IP string `json:"ip"`
	OS string `json:"os"`
}

type Config struct {
	Servers []Server `json:"servers"`
}

func rebootWindowsWinRM(ip string, min int) error {
	endpoint := winrm.NewEndpoint(ip, 5985, false, false, nil, nil, nil, 0)

	user := "pab"
	password := "P@ssw0rd"

	client, err := winrm.NewClient(endpoint, user, password)
	if err != nil {
		return fmt.Errorf("ошибка создания клиента WinRM: %v", err)
	}

	sec := min * 60
	command := fmt.Sprintf("shutdown /r /t %d /f", sec)

	stdout, stderr, exitCode, err := client.RunWithString(command, "")
	if err != nil {
		return fmt.Errorf("ошибка выполнения WinRM команды: %v", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("команда вернула код %d, stdout: %s, stderr: %s", exitCode, stdout, stderr)
	}

	fmt.Printf("WinRM: %s\n", stdout)
	return nil
}

func main() {
	data, err := os.ReadFile("servers.json")
	if err != nil {
		fmt.Println("Ошибка чтения файла server.json: %v\n", err)
		return
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		fmt.Printf("Ошибка парсинга JSON: %v\n", err)
		return
	}

	fmt.Println("Доступные серверы:")
	for i, s := range config.Servers {
		fmt.Printf("%d. %s (%s)\n", i+1, s.IP, s.OS)
	}

	fmt.Printf("Выберите номер сервера: ")
	var choice int
	fmt.Scanln(&choice)

	if choice < 1 || choice > len(config.Servers) {
		fmt.Println("Неверный номер")
		return
	}
	selected := config.Servers[choice-1]

	fmt.Print("Через сколько минут перезагрузить? ")
	var min int
	fmt.Scanln(&min)

	if min <= 0 {
		fmt.Println("Минуты должны быть положительным числом")
		return
	}

	switch selected.OS {
	case "windows":
		err = rebootWindowsWinRM(selected.IP, min)
		if err != nil {
			fmt.Printf("❌ Ошибка перезагрузки Windows сервера: %v\n", err)
		} else {
			fmt.Printf("✅ Команда перезагрузки отправлена на %s\n", selected.IP)
		}
	case "linux":
		// (добавим позже)
	default:
		fmt.Printf("Неизвестная ОС: %s\n", selected.OS)
	}

	fmt.Printf("\n✅ Выбран сервер %s (%s). Перезагрузка через %d минут.\n", selected.IP, selected.OS, min)
}
