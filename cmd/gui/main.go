package main

import (
	"fmt"
	"projectshop/internal/models"
	"projectshop/internal/store"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Shop Manager Pro")
	myWindow.Resize(fyne.NewSize(750, 650))

	s := store.Storage{Items: make(map[string]models.Product)}

	var displayProducts []models.Product
	var list *widget.List

	syncData := func(filter string) {
		displayProducts = nil
		for name, p := range s.Items {
			if filter == "" || strings.Contains(strings.ToLower(name), strings.ToLower(filter)) {
				displayProducts = append(displayProducts, p)
			}
		}
		if list != nil {
			list.Refresh()
		}
	}

	list = widget.NewList(
		func() int { return len(displayProducts) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel(""),
				layout.NewSpacer(),
				widget.NewButtonWithIcon("Buy", theme.ConfirmIcon(), func() {}),
				widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {}),
			)
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			if id >= len(displayProducts) { return }
			p := displayProducts[id]
			box := item.(*fyne.Container)
			label := box.Objects[0].(*widget.Label)
			buyBtn := box.Objects[2].(*widget.Button)
			delBtn := box.Objects[3].(*widget.Button)

			label.SetText(fmt.Sprintf("%-20s | %.2f руб. | %d шт.", p.Name, p.Price, p.Amount))

			buyBtn.OnTapped = func() {
				amountEntry := widget.NewEntry()
				items := []*widget.FormItem{widget.NewFormItem("Количество", amountEntry)}
				dialog.ShowForm("Покупка: "+p.Name, "Оплатить", "Отмена", items, func(b bool) {
					if !b { return }
					buyAmount, err := strconv.Atoi(amountEntry.Text)
					if err != nil || buyAmount <= 0 {
						dialog.ShowError(fmt.Errorf("Введите корректное число"), myWindow)
						return
					}
					if err := s.Buy(p.Name, buyAmount); err != nil {
						dialog.ShowError(err, myWindow)
					} else {
						syncData("")
						dialog.ShowInformation("Успех", fmt.Sprintf("К оплате: %.2f руб.", float64(buyAmount)*p.Price), myWindow)
					}
				}, myWindow)
			}

			delBtn.OnTapped = func() {
				dialog.ShowConfirm("Удаление", "Удалить "+p.Name+"?", func(b bool) {
					if b {
						s.Delete(p.Name)
						syncData("")
					}
				}, myWindow)
			}
		},
	)

	nameEntry := widget.NewEntry()
	priceEntry := widget.NewEntry()
	amountEntry := widget.NewEntry()
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Найти по названию...")
	searchEntry.OnChanged = syncData

	addBtn := widget.NewButtonWithIcon("Добавить в базу", theme.ContentAddIcon(), func() {
		pr, errP := strconv.ParseFloat(strings.ReplaceAll(priceEntry.Text, ",", "."), 64)
		am, errA := strconv.Atoi(amountEntry.Text)

		if errP != nil || errA != nil || strings.TrimSpace(nameEntry.Text) == "" {
			dialog.ShowError(fmt.Errorf("Заполните все поля корректно"), myWindow)
			return
		}

		if err := s.Add(models.Product{Name: nameEntry.Text, Price: pr, Amount: am}); err != nil {
			dialog.ShowError(err, myWindow)
		} else {
			nameEntry.SetText("")
			priceEntry.SetText("")
			amountEntry.SetText("")
			syncData("")
		}
	})

	form := container.NewVBox(
		widget.NewLabelWithStyle("СКЛАД", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewForm(
			widget.NewFormItem("Наименование", nameEntry),
			widget.NewFormItem("Цена (руб)", priceEntry),
			widget.NewFormItem("Количество", amountEntry),
		),
		addBtn,
		widget.NewSeparator(),
		searchEntry,
	)

	myWindow.SetContent(container.NewBorder(form, nil, nil, nil, list))
	myWindow.CenterOnScreen()
	myWindow.ShowAndRun()
}