package main

import (
	"log"
	"myapp/internal/repo"
	"myapp/internal/server"
	"myapp/internal/service"
	"time"
)

func main() {
	//cfg, err := repo.LoadConfig("configs/app.json")
	cp := repo.NewFileConfigProvider("configs/app.json")
	cfg, err := cp.GetConfig()
	if err != nil {
		log.Fatalf("чтение конфига: %v", err)
	}
	r := repo.NewUserRepo()
	svc := service.NewUserService(r)

	startServer := time.Now()

	server := server.NewServer(svc, startServer, cfg.Server.Port, cfg.Server.ShutdownTimeoutSec)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}

}

// ========================================================================

// type Init interface {
// 	Init(ch chan<- model.InitResult)
// }

// func main() {
// 	cfg, err := repo.LoadConfig("configs/app.json")
// 	if err != nil {
// 		log.Fatalf("чтение конфига: %v", err)
// 	}
// 	fmt.Println("cfg_name: ", cfg.AppName)
// 	fmt.Println("len services: ", len(cfg.Services))

// 	services := []Init{}

// 	for _, sc := range cfg.Services {
// 		var svc Init
// 		switch sc.Name {
// 		case "UserService":
// 			svc = repo.NewUserService(sc.DelayMs)

// 		case "OrderService":
// 			svc = repo.NewOrderService(sc.DelayMs)

// 		case "NotificationService":
// 			svc = repo.NewNotificationService(sc.DelayMs)
// 		default:
// 			fmt.Fprintf(os.Stderr, "⚠️ неизвестный сервис: %s\n", sc.Name)
// 			continue
// 		}
// 		services = append(services, svc)

// 	}

// 	var wg sync.WaitGroup
// 	ch := make(chan model.InitResult, 10)

// 	for _, svc := range services {
// 		wg.Add(1)
// 		go func(s Init) {
// 			defer wg.Done()
// 			s.Init(ch)
// 		}(svc)
// 	}

// 	wg.Wait()
// 	close(ch)
// 	hasError := false
// 	for result := range ch {
// 		if result.Err != nil {
// 			fmt.Fprintf(os.Stderr,
// 				"❌ %s: %v\n", result.ServiceName, result.Err)
// 			hasError = true
// 		} else {
// 			fmt.Printf("✅ %s: готов\n", result.ServiceName)
// 		}
// 	}

// 	if hasError {
// 		os.Exit(1)
// 	}

// 	fmt.Println("Все сервисы запущены!")
// }

// =================================================================================

// func main() {
// 	r := repo.NewUserRepo()
// 	svc := service.NewUserService(r)
// 	list, err := svc.List()
// 	if err != nil {
// 		fmt.Fprintf(os.Stderr, "Ошибка вызова list: %v", err)
// 		os.Exit(1)
// 	}

// 	for _, v := range list {
// 		fmt.Printf("%s <%s>\n", v.Name, v.Email)
// 	}

// }

// func main() {
// 	cfg, err := repo.LoadConfig("configs/app.json")
// 	if err != nil {
// 		log.Fatalf("Ошибка чтения конфига: %v", err)
// 	}

// 	type Init interface {
// 		Init(ch chan<- model.InitResult)
// 	}
// 	services := []Init{}
// 	for _, sc := range cfg.Services {
// 		var svc Init

// 		switch sc.Name {
// 		case "UserService":
// 			svc = repo.NewUserService(sc.DelayMs)

// 		case "OrderService":
// 			svc = repo.NewOrderService(sc.DelayMs)

// 		case "NotificationService":
// 			svc = repo.NewNotificationService(sc.DelayMs)
// 		default:
// 			fmt.Fprintf(os.Stderr, "⚠️ неизвестный сервис: %s\n", sc.Name)
// 			continue
// 		}
// 		services = append(services, svc)

// 	}
// 	var wg sync.WaitGroup
// 	ch := make(chan model.InitResult)

// 	for _, svc := range services {
// 		wg.Add(1)
// 		go func(s Init) {
// 			defer wg.Done()
// 			s.Init(ch)
// 		}(svc)
// 	}

// 	go func() {
// 		wg.Wait()
// 		close(ch)
// 	}()

// 	for res := range ch {
// 		if res.Err != nil {
// 			fmt.Printf("❌ %s: %v\n", res.ServiceName, res.Err)
// 		} else {
// 			fmt.Printf("✅ %s: готов\n", res.ServiceName)
// 		}
// 	}

// }
