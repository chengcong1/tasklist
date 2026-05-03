package services

import (
	"changeme/utils"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type AppService struct {
	App *application.App
	// SecondWindow *application.WebviewWindow
	Mainwindow *application.WebviewWindow

	// Config *AppConfigService

	Tray *application.SystemTray
	// I18nFS        embed.FS
	Menu *application.Menu
	// MenuQuit      *application.MenuItem
	// MenuSetting   *application.MenuItem
	// MenuSecondBar *application.MenuItem
	// MenuVersion   *application.MenuItem
}

func (a *AppService) SetApp(app *application.App) {
	a.App = app

	// isWindows := runtime.GOOS == "windows"
	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	mainwindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "tasklist",
		// Frameless: isWindows,

		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		Windows: application.WindowsWindow{
			DisableIcon: true,
		},
		//BackgroundColour: application.NewRGB(27, 38, 54),
		URL: "/",
		// 设置窗口大小
		Width:  350,
		Height: 400,
		// X:      1000,
		// Y:      220,
	})
	a.Mainwindow = mainwindow

	a.Mainwindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		// Prevent the window from closing
		a.Mainwindow.Hide()
		e.Cancel() // 取消关闭事件
	})

	InitTray(a)
}

// 加载系统托盘菜单
func InitTray(a *AppService) {
	a.Tray = a.App.SystemTray.New()
	// a.Tray.SetIcon(iconBytes)
	// if runtime.GOOS == "darwin" {
	// 	a.Tray.SetTemplateIcon(iconBytes)
	// }
	a.Tray.SetLabel("SuiDemo")
	LoadAppMenu(a)
}

// 创建托盘菜单具体项
func LoadAppMenu(a *AppService) {
	a.Menu = application.NewMenu()
	a.Menu.Add("显示窗口").OnClick(func(ctx *application.Context) {
		//platform.ActivateApp()
		a.Mainwindow.Show()
		a.Mainwindow.Focus()
	})
	a.Menu.Add("隐藏窗口").OnClick(func(ctx *application.Context) {
		//platform.ActivateApp()
		a.Mainwindow.Hide()
	})
	a.Menu.AddSeparator()
	a.Menu.Add("导出CSV").OnClick(func(ctx *application.Context) {
		// 将任务导出CSV文件
		utils.Json2csv("tasks.json", "tasks.csv")
	})
	a.Menu.Add("打开存储目录").OnClick(func(ctx *application.Context) {
		// 打开存储目录
		utils.OpenStorageDir("tasks.json")
	})

	a.Menu.AddSeparator()
	a.Menu.Add("清理3个月前的任务").OnClick(func(ctx *application.Context) {
		// 清理3天前的任务
		utils.CleanTasks()
	})
	a.Menu.Add("打开设置").SetEnabled(false)
	a.Menu.AddSeparator()
	a.Menu.Add("版本：v0.0.1").SetEnabled(false)
	a.Menu.AddSeparator()
	a.Menu.Add("退出").OnClick(func(ctx *application.Context) {
		a.App.Quit()
	})
	a.Tray.SetMenu(a.Menu)
}
