package main

import (
    "encoding/json"
    "flag"
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strings"

    "github.com/LYH2263/go-bloomshard"
)

func main() {
    addr := flag.String("addr", ":8244", "listen")
    node := flag.String("node", "local", "node id")
    flag.Parse()

    f, err := bloomshard.New(bloomshard.Options{NodeID: *node, AuditPath: "audit"})
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()

    web := "web"
    if _, err := os.Stat(web); err != nil {
        web = filepath.Join("..", "..", "web")
    }

    mux := http.NewServeMux()
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        http.ServeFile(w, r, filepath.Join(web, "index.html"))
    })
    mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, f.Health())
    })
    mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, f.Stats())
    })
    mux.HandleFunc("/api/shards", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, f.ListShards())
    })
    mux.HandleFunc("/api/estimate", func(w http.ResponseWriter, r *http.Request) {
        est, err := f.Estimate(r.Context())
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, est)
    })
    mux.HandleFunc("/api/insert", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", http.StatusMethodNotAllowed)
            return
        }
        body, err := io.ReadAll(r.Body)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        var req struct {
            ShardID string `json:"shard_id"`
            Key     string `json:"key"`
        }
        if err := json.Unmarshal(body, &req); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        if err := f.Insert(r.Context(), req.ShardID, []byte(req.Key)); err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, map[string]string{"status": "inserted"})
    })
    mux.HandleFunc("/api/contains", func(w http.ResponseWriter, r *http.Request) {
        shardID := r.URL.Query().Get("shard")
        key := r.URL.Query().Get("key")
        ok, err := f.Contains(r.Context(), shardID, []byte(key))
        if err != nil {
            http.Error(w, err.Error(), 404)
            return
        }
        writeJSON(w, map[string]any{"contains": ok})
    })
    mux.HandleFunc("/api/merge", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", http.StatusMethodNotAllowed)
            return
        }
        body, err := io.ReadAll(r.Body)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        var req struct {
            Target string `json:"target"`
            Source string `json:"source"`
        }
        if err := json.Unmarshal(body, &req); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        if err := f.MergeShard(r.Context(), req.Target, req.Source); err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, map[string]string{"status": "merged"})
    })
    mux.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
        snap, err := f.ExportSnapshot()
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, snap)
    })
    mux.HandleFunc("/api/import", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", http.StatusMethodNotAllowed)
            return
        }
        body, err := io.ReadAll(r.Body)
        if err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        var snap bloomshard.Snapshot
        if err := json.Unmarshal(body, &snap); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        if err := f.ImportSnapshot(snap); err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, map[string]string{"status": "imported"})
    })

    log.Printf("bloomshardd %s", *addr)
    log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(v)
}

func unused(s string) { _ = strings.TrimSpace(s) }
