package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"

	"github.com/kevinprada/bank/internal/config"
	"github.com/kevinprada/bank/internal/controller"
	"github.com/kevinprada/bank/internal/db"
	"github.com/kevinprada/bank/internal/repository"
	"github.com/kevinprada/bank/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	dbConn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer dbConn.Close()
	if err := db.Migrate(context.Background(), dbConn); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	repo := repository.NewAccountRepository()
	service := service.NewAccountService(dbConn, repo)
	acctCtl := controller.NewAccountController(service)

	r := chi.NewRouter()
    // Middlewares: recover from panics and basic request logging
    r.Use(middleware.Recoverer)
    r.Use(middleware.Logger)

    // Root page with simple HTML forms to interact with the API
    r.Get("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/html; charset=utf-8")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Mini Banco API</title>
  <style>
    body{font-family:system-ui,Segoe UI,Roboto,Arial,sans-serif;margin:24px;background:#111;color:#eee}
    h1{margin-top:0}
    section{border:1px solid #333;padding:16px;border-radius:10px;margin-bottom:16px;background:#181818}
    label{display:block;margin:6px 0}
    input{padding:6px;border-radius:6px;border:1px solid #333;background:#0f0f0f;color:#eee}
    button{padding:8px 12px;border-radius:8px;border:1px solid #333;background:#2b6cb0;color:#fff;cursor:pointer}
    pre{white-space:pre-wrap;background:#0e0e0e;padding:12px;border-radius:8px;border:1px solid #333}
  </style>
  </head>
<body>
  <h1>Mini Banco (Go + SQLite)</h1>
  <p>Usa estos formularios para llamar a la API.</p>

  <section>
    <h2>Crear cuenta</h2>
    <label>Owner <input id="owner" placeholder="Alice" /></label>
    <button onclick="createAccount()">Crear</button>
  </section>

  <section>
    <h2>Consultar cuenta</h2>
    <label>ID <input id="getId" type="number" value="1" /></label>
    <button onclick="getAccount()">Consultar</button>
  </section>

  <section>
    <h2>Depositar</h2>
    <label>ID <input id="depId" type="number" value="1" /></label>
    <label>Monto (centavos) <input id="depAmt" type="number" value="1000" /></label>
    <button onclick="deposit()">Depositar</button>
  </section>

  <section>
    <h2>Retirar</h2>
    <label>ID <input id="wdId" type="number" value="1" /></label>
    <label>Monto (centavos) <input id="wdAmt" type="number" value="500" /></label>
    <button onclick="withdraw()">Retirar</button>
  </section>

  <section>
    <h2>Transferir</h2>
    <label>De (ID) <input id="trFrom" type="number" value="1" /></label>
    <label>A (ID) <input id="trTo" type="number" value="2" /></label>
    <label>Monto (centavos) <input id="trAmt" type="number" value="300" /></label>
    <button onclick="transfer()">Transferir</button>
  </section>

  <section>
    <h2>Respuesta</h2>
    <pre id="out">(sin resultados)</pre>
  </section>

  <script>
    const out = document.getElementById('out');
    function show(v){ out.textContent = typeof v === 'string' ? v : JSON.stringify(v, null, 2); }
    async function toData(res){
      const ct = res.headers.get('content-type') || '';
      if (ct.includes('application/json')) { return await res.json(); }
      return await res.text();
    }
    async function call(url, opts){
      try {
        const res = await fetch(url, opts);
        const data = await toData(res);
        if (!res.ok) { show({status: res.status, error: data}); return; }
        show(data);
      } catch (e) { show(String(e)); }
    }

    async function createAccount(){
      const owner = document.getElementById('owner').value || 'Alice';
      await call('/accounts', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({owner}) });
    }
    async function getAccount(){
      const id = document.getElementById('getId').value;
      await call('/accounts/'+id);
    }
    async function deposit(){
      const id = document.getElementById('depId').value;
      const amountCents = Number(document.getElementById('depAmt').value);
      await call('/accounts/'+id+'/deposit', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({amountCents}) });
    }
    async function withdraw(){
      const id = document.getElementById('wdId').value;
      const amountCents = Number(document.getElementById('wdAmt').value);
      await call('/accounts/'+id+'/withdraw', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({amountCents}) });
    }
    async function transfer(){
      const fromId = Number(document.getElementById('trFrom').value);
      const toId = Number(document.getElementById('trTo').value);
      const amountCents = Number(document.getElementById('trAmt').value);
      await call('/accounts/transfer', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({fromId, toId, amountCents}) });
    }
  </script>
</body>
</html>`))
    })
    r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK); _, _ = w.Write([]byte("ok")) })
	r.Mount("/accounts", acctCtl.Routes())

	log.Printf("listening on %s (db=%s)", cfg.HTTPAddr, cfg.DBPath)
	if err := http.ListenAndServe(cfg.HTTPAddr, r); err != nil {
		log.Fatal(err)
	}
}