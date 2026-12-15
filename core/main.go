package main

// I am THE SWARM – klaster obliczeniowy z różnych urządzeń.
// Jeden program na każde urządzenie: jednocześnie koordynator i agent.

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

func main() {
	dataDir := flag.String("data", defaultDataDir(), "folder danych aplikacji")
	port := flag.Int("port", 0, "port panelu/API (domyślnie 7700)")
	adv := flag.String("advertise", "", "adres IP widoczny dla innych urządzeń (domyślnie wykrywany)")
	name := flag.String("name", "", "nazwa urządzenia")
	showVer := flag.Bool("version", false, "pokaż wersję")
	wake := flag.Bool("wake", false, "tylko poproś koordynatora o zgodę na dołączenie (kod wyjścia 0 = zgoda)")
	wakeTimeout := flag.Duration("wake-timeout", 9*time.Minute, "jak długo czekać na zgodę w trybie -wake")
	sysUpdate := flag.Bool("system-update", false, "Linux (root): zainstaluj paczkę .deb wydania wskazanego w /var/lib/iamtheswarm/update-request")
	autostart := flag.Bool("autostart", false, "uruchomienie automatyczne (system, logowanie, Wi‑Fi) – w trybie „zapytaj” czeka na zgodę")
	genkey := flag.Bool("genkey", false, "wygeneruj parę kluczy do podpisywania aktualizacji i zakończ")
	signFile := flag.String("sign", "", "podpisz plik kluczem z SWARM_SIGN_KEY (wypisz podpis base64) i zakończ")
	flag.Parse()
	if *genkey {
		genKeyAndPrint()
		return
	}
	if *signFile != "" {
		signFileAndPrint(*signFile)
		return
	}
	if *showVer {
		fmt.Println("I am THE SWARM", appVersion, appBuild)
		return
	}
	log.SetFlags(log.Ltime)
	if *sysUpdate {
		u := runSystemUpdate()
		i := runSystemInstall() // prośba o instalację programu (Narzędzia → Programy)
		os.Exit(maxInt(u, i))
	}
	setupResolver() // Android: DNS z sieci telefonu (bez /etc/resolv.conf)
	useBundledLlama()

	migrated := migrateAppDataIfNeeded(*dataDir)
	openFileLog(*dataDir)
	if migrated {
		logf("Przeniesiono dane aplikacji do %s (modele, pobrane i wyniki zostają na miejscu).", *dataDir)
	}
	cfg, err := loadConfig(*dataDir)
	if err != nil {
		log.Fatalf("Błąd konfiguracji: %v", err)
	}
	setKeepAwake(cfg.Snapshot().KeepScreenOn)
	setLogLevel(cfg.Snapshot().LogLevel)
	logLang = normLang(cfg.Snapshot().Lang)
	if logLang == "" {
		logLang = systemLang()
	}
	rollbackIfCrashLooping(*dataDir) // przywróć poprzednią wersję, jeśli nowa wpadła w pętlę restartów
	loadForce(*dataDir)
	forceMode = func() (bool, string) { L := cfg.Snapshot().Limits; return L.Mode == "force", forceSig(L) }
	killedBefore := !*wake && startAliveMark(*dataDir)
	addToolPaths(cfg.Snapshot()) // programy zainstalowane przez rój (Narzędzia → Programy)
	cfg.Update(func(c *Config) {
		if *port > 0 {
			c.HTTPPort = *port
		}
		if *adv != "" {
			c.Advertise = *adv
		}
		if *name != "" {
			c.Name = *name
		}
	})
	if *wake {
		os.Exit(runWakeCLI(cfg.Snapshot(), *dataDir, *wakeTimeout))
	}
	snap := cfg.Snapshot()
	sweepModelsMove(snap, *dataDir)
	ensureDirs(snap)
	ip := snap.Advertise
	if ip == "" {
		ip = localIP()
	}
	self := NodeInfo{ID: snap.NodeID, Name: snap.Name, HTTP: net.JoinHostPort(ip, strconv.Itoa(snap.HTTPPort)), Platform: platformName(), Arch: runtime.GOARCH}
	setSelfHTTP(self.HTTP)

	ctx, cancel := context.WithCancel(context.Background())
	app := &App{cfg: cfg, dataDir: *dataDir, self: self, ctx: ctx, started: time.Now()}
	app.cl = newCluster(cfg, *dataDir, self)
	forceEvent = app.event
	if killedBefore { // poprzednia aplikacja została siłowo zamknięta (np. brak pamięci)
		go func() { time.Sleep(10 * time.Second); forceKilled("aplikację roju") }()
	}
	app.ag = newAgent(cfg, app.cl, self)
	app.sch = newScheduler(app.cl)
	app.disc = newDiscovery(app)
	app.adoptProcs() // models from the previous run keep running
	go app.procWatch()
	if !localLab() {
		go app.disc.Run(ctx)
	}
	app.cl.resolve = app.disc.AddrOf
	go app.watchIP()
	go ensureLinger()
	if !localLab() {
		go app.updateLoop()
	}
	go app.watchBinary()
	go app.desktopUpdateAsk()
	go app.watchInstallResult()
	go confirmUpdateHealthy(*dataDir) // po 90 s zdrowego działania skasuj kopię poprzedniej wersji

	app.applySecurity()
	go app.securityLoop()
	handler := app.routes()
	go app.serveTLS(handler) // szyfrowany port: urządzenia roju (mTLS) i panel przez HTTPS
	srv := &http.Server{Addr: listenAddr(fmt.Sprintf(":%d", snap.HTTPPort)), Handler: handler, ReadHeaderTimeout: 15 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Nie można otworzyć portu %d: %v", snap.HTTPPort, err)
		}
	}()

	fmt.Println("════════════════════════════════════════════")
	fmt.Println("  I am THE SWARM", appVersion, "–", platformName(), runtime.GOARCH)
	fmt.Println("════════════════════════════════════════════")
	fmt.Printf("  Panel na tym urządzeniu: http://127.0.0.1:%d\n", snap.HTTPPort)
	fmt.Printf("  Panel z innych urządzeń: http://%s\n", self.HTTP)
	if snap.SetupDone {
		fmt.Printf("  Koordynator (gdy działa mDNS): http://%s:%d\n", mdnsName, snap.HTTPPort)
		app.maybeBootstrapNew()
		if *autostart && snap.AutoJoin != "auto" && !skipGate(*dataDir) {
			fmt.Println("  Uruchomienie automatyczne – czekam na zgodę na dołączenie do roju")
			go app.runGate()
		} else {
			app.startServices()
		}
	} else {
		fmt.Println("  Pierwsze uruchomienie – otwórz panel i przejdź kreator.")
	}
	fmt.Println("  Dane aplikacji:", *dataDir)
	fmt.Println()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	fmt.Println("Zamykanie…")
	if exeReplaced() || recentlyAdopted() {
		// instalator paczki podmienił program i uruchamia usługę ponownie – models stay loaded
		_, _, keepModels := app.updateRestartPolicy()
		os.WriteFile(skipGateMarker(app.dataDir), []byte("update"), 0o644)
		app.restartKeep(0, keepModels)
	}
	cancel()
	app.shutdownAll()
	sctx, c2 := context.WithTimeout(context.Background(), 3*time.Second)
	defer c2()
	srv.Shutdown(sctx)
	markCleanExit()
}

func (a *App) startServices() {
	a.startOnce.Do(func() {
		go a.cl.Run(a.ctx)
		go a.ag.Run(a.ctx)
		go a.sch.Run()
		go a.rejoinLoop()
		if !localLab() {
			go a.ollamaServerLoop()
		}
		logf("Urządzenie %s działa w klastrze „%s”", a.cfg.Snapshot().Name, a.cfg.Snapshot().ClusterName)
	})
}

// rejoinLoop – jeśli koordynator nas nie zna (np. utracony stan), dołączamy ponownie.
func (a *App) rejoinLoop() {
	for range time.Tick(5 * time.Second) {
		known := false
		a.cl.View(func(s *State) { _, known = s.Nodes[a.self.ID] })
		if a.ag.notInSwarm.Load() { // removed by the coordinator – our copy of the state is old
			known = false
		}
		if known || a.cl.IsLeader() {
			continue
		}
		cfg := a.cfg.Snapshot()
		info := a.self
		info.Name = cfg.Name
		info.HTTP = selfHTTP()
		var cands []string
		if addr, _ := a.cl.LeaderHTTP(0); addr != "" {
			cands = append(cands, addr)
		}
		cands = append(cands, a.disc.Candidates()...)
		for _, addr := range cands {
			if addr == selfHTTP() {
				continue
			}
			var resp joinResp
			if tlsCall(addr, "/internal/join", cfg.ClusterKey, info, &resp, 5*time.Second, !encOn.Load()) == nil {
				a.cl.learnLeader(resp.LeaderID, resp.LeaderHTTP)
				break
			}
		}
	}
}

// watchIP – telefon/komputer dostał nowy adres (inna sieć Wi‑Fi, restart routera):
// aktualizujemy własny adres bez restartu aplikacji. Inne urządzenia dowiedzą się
// z raportu albo z rozgłoszeń UDP.
func (a *App) watchIP() {
	for range time.Tick(10 * time.Second) {
		cfg := a.cfg.Snapshot()
		if cfg.Advertise != "" {
			continue
		}
		ip := localIP()
		if ip == "127.0.0.1" {
			continue // chwilowo bez sieci – zostawiamy stary adres
		}
		addr := net.JoinHostPort(ip, strconv.Itoa(cfg.HTTPPort))
		if addr != selfHTTP() {
			logf("Zmiana adresu w sieci: %s → %s", selfHTTP(), addr)
			setSelfHTTP(addr)
		}
	}
}

// shutdown – zatrzymanie silników przed wyjściem (zamknięcie, zdalny restart).
func (a *App) shutdown() {
	a.ag.be.Stop()
	a.ag.be.EnsureRPC(false)
	ensureRPCTunnelServer(false, 0)
}
