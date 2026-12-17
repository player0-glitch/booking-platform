// middlware is an application-level bundle that holds several middlewares together rather than being
// a big middleware itself
package middleware

type Middlewares struct {
	Authorisation  *Authorisation
	Authentication *Authentication
	Session        *Session
}

func New(
	authorisation *Authorisation,
	authentication *Authentication,
	session *Session) *Middlewares {
	return &Middlewares{
		Authorisation:  authorisation,
		Authentication: authentication,
		Session:        session,
	}
}
