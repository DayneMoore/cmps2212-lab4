package main
import(
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"
	"os"
)

type responseWriter struct {
	http.ResponseWriter //embed the real ResponseWriter
	statusCode int
}

//Dependency injection
type application struct {
	logger *slog.Logger
}

//handlers
func (app *application) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "status: available\n")
	app.logger.Info("Health check Handler called")
}

func (app *application) listBooks(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "List of books (coming soon) \n")
	app.logger.Info("listBooks Handler called")
}

func (app *application) getBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "get book with id: %s\n", id)
	app.logger.Info("getBook Handler called", "id", id)
}

func (app *application) createBook(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "book created (coming soon) \n")
	app.logger.Info("createBook Handler called")
}

func (app *application) deleteBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.WriteHeader(http.StatusNoContent)
	app.logger.Info("deleteBook Handler called", "id", id)
}


//WriteHeader intercepts the status code before forwarding it.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		//Wrap the real writer with our custom one, pre-set to 200
		rw := &responseWriter{w, http.StatusOK}
	
		//Pass the wrapped writer to the next handler
		next.ServeHTTP(rw, r)

		//The handler has now finished. rw.StatusCode holds the real status.
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.statusCode, time.Since(start))
	})
}

func main() {
// Create a structured logger writing to stdout
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
// Inject the logger into the application struct
app := &application{
logger: logger,
}
// Register routes with method-qualified patterns (Go 1.22+)
mux := http.NewServeMux()
mux.HandleFunc("GET /v1/healthcheck", app.healthCheck)
mux.HandleFunc("GET /v1/books", app.listBooks)
mux.HandleFunc("GET /v1/books/{id}", app.getBook)
mux.HandleFunc("POST /v1/books", app.createBook)
mux.HandleFunc("DELETE /v1/books/{id}", app.deleteBook)
// Log a message before the server starts
logger.Info("starting server", "addr", ":4000")
// Wrap the entire router with logging middleware
err := http.ListenAndServe(":4000", loggingMiddleware(mux))
log.Fatal(err)
}