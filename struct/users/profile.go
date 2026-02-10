package users

type Profile struct {
	Name   string
	Uid    string
	salary float64
	Age    int
}

func (u *Profile)ModfifyName(newName string){
	u.Name = newName
}
func (u *Profile)ModfifyAge(newAge int){
	u.Age = newAge
}
