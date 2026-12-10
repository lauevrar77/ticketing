package app

import (
	"io/fs"
	"net/http"

	accountcontroller "osl.ifapme.be/controllers/account"
	authcontroller "osl.ifapme.be/controllers/auth"
	operatorcontroller "osl.ifapme.be/controllers/operator"
	ticketcontroller "osl.ifapme.be/controllers/ticket"
)

// newRouter assemble les routes de l'application. Les pages opérateur sont
// protégées par le garde d'authentification.
func newRouter(
	auth *authcontroller.Controller,
	tickets *ticketcontroller.Controller,
	operators *operatorcontroller.Controller,
	account *accountcontroller.Controller,
	webFS fs.FS,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", tickets.Home)
	mux.HandleFunc("GET /tickets/new", tickets.NewTicket)
	mux.HandleFunc("POST /tickets", tickets.CreateTicket)
	mux.HandleFunc("GET /tickets", auth.RequireOperator(tickets.ListTickets))
	mux.HandleFunc("GET /tickets/{token}", tickets.ShowTicket)
	mux.HandleFunc("POST /tickets/{token}/comments", tickets.AddComment)
	mux.HandleFunc("GET /tickets/{token}/edit", auth.RequireOperator(tickets.EditTicket))
	mux.HandleFunc("POST /tickets/{token}/edit", auth.RequireOperator(tickets.UpdateTicket))

	mux.HandleFunc("GET /login", auth.LoginForm)
	mux.HandleFunc("POST /login", auth.Login)
	mux.HandleFunc("POST /logout", auth.RequireOperator(auth.Logout))

	mux.HandleFunc("GET /operators", auth.RequireOperator(operators.ListOperators))
	mux.HandleFunc("GET /operators/new", auth.RequireOperator(operators.NewOperator))
	mux.HandleFunc("POST /operators", auth.RequireOperator(operators.CreateOperator))
	mux.HandleFunc("POST /operators/{id}/activate", auth.RequireOperator(operators.ActivateOperator))
	mux.HandleFunc("POST /operators/{id}/deactivate", auth.RequireOperator(operators.DeactivateOperator))

	mux.HandleFunc("GET /account/password", auth.RequireOperator(account.PasswordForm))
	mux.HandleFunc("POST /account/password", auth.RequireOperator(account.ChangePassword))

	mux.Handle("GET /static/", http.FileServerFS(webFS))

	return mux
}
