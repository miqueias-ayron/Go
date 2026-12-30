package users

type UserRepository struct {
    users  map[int]User
    nextID int
}

func (r *UserRepository) Create(user User) User {
	if r.users == nil {
		r.users = make(map[int]User)
	}

	r.nextID++
	user.ID = r.nextID
	r.users[user.ID] = user

	return user
}

func (r *UserRepository) GetByID(id int ) (User, bool) {
	user, exists := r.users[id]
	return user, exists
}

func (r *UserRepository) Update(user User) bool {

	_, exists := r.users[user.ID]

	if !exists {
		return false
	}

	r.users[user.ID] = user

	return true
}

func (r *UserRepository) Delete(id int) bool {
	if _,exists := r.users[id]; !exists {
		return false
	}

	delete(r.users, id)

	return true
}