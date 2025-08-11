package service

type SignIn struct {
	UserName string
	Password string
}

type CreateNote struct {
	Title   string
	Content string
	UserID  int
}

type Login struct {
	UserName string
	Password string
}

type UpdateNote struct {
	ID      int
	Title   string
	Content string
	UserID  int
}
