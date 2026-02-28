package auth

type IService interface {
	Login(req LoginRequest) (string, error)
}
