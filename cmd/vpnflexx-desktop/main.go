package main

import (
	"fmt"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"vpnflexx-linux-fork/internal/connector"
	"vpnflexx-linux-fork/internal/vpn"
)

func main() {
	a := app.NewWithID("com.vpnflexx.desktop")
	w := a.NewWindow("VPNFlexx Desktop")
	w.Resize(fyne.NewSize(920, 620))

	mgr := connector.NewManager()
	configs := make([]vpn.Config, 0)
	currentConnection := ""

	status := widget.NewLabel("Готово. Импортируйте файл с конфигами.")
	listData := make([]string, 0)
	list := widget.NewList(
		func() int { return len(listData) },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(i widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(listData[i]) },
	)

	selected := -1
	list.OnSelected = func(id widget.ListItemID) {
		selected = id
		status.SetText(fmt.Sprintf("Выбран: %s", listData[id]))
	}

	importBtn := widget.NewButton("Импорт из файла", func() {
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				status.SetText("Ошибка открытия файла: " + err.Error())
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()

			data, err := os.ReadFile(reader.URI().Path())
			if err != nil {
				status.SetText("Ошибка чтения файла: " + err.Error())
				return
			}

			parsed, err := vpn.ParseText(string(data))
			if err != nil {
				status.SetText("Ошибка парсинга: " + err.Error())
				return
			}
			configs = parsed
			listData = listData[:0]
			for _, cfg := range configs {
				listData = append(listData, fmt.Sprintf("%s | %s | %s", strings.ToUpper(cfg.Protocol), cfg.Name, cfg.Endpoint()))
			}
			selected = -1
			list.Refresh()
			status.SetText(fmt.Sprintf("Импортировано конфигов: %d", len(configs)))
		}, w).Show()
	})

	connectBtn := widget.NewButton("Подключиться", func() {
		if selected < 0 || selected >= len(configs) {
			status.SetText("Сначала выберите конфиг из списка")
			return
		}
		cfg := configs[selected]
		name, err := mgr.Connect(cfg)
		if err != nil {
			status.SetText("Ошибка подключения: " + err.Error())
			return
		}
		currentConnection = name
		status.SetText("Подключено: " + name)
	})

	disconnectBtn := widget.NewButton("Отключиться", func() {
		if currentConnection == "" {
			status.SetText("Нет активного подключения от VPNFlexx")
			return
		}
		if err := mgr.Disconnect(currentConnection); err != nil {
			status.SetText("Ошибка отключения: " + err.Error())
			return
		}
		status.SetText("Отключено: " + currentConnection)
		currentConnection = ""
	})

	note := widget.NewRichTextFromMarkdown("**Важно:** подключение реализовано для WireGuard через NetworkManager (`nmcli`). Остальные протоколы импортируются и отображаются, backend-подключение будет добавлено следующим этапом.")

	toolbar := container.NewHBox(importBtn, connectBtn, disconnectBtn)
	content := container.NewBorder(toolbar, status, nil, nil, container.NewVBox(note, list))
	w.SetContent(content)
	w.ShowAndRun()
}
