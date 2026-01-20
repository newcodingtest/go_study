package accounts

import (
	"errors"
	"fmt"
)

// Account struct
type Account struct {
	owner   string
	balance int
}

var errNoMoney = errors.New("돈이 없습니다.")

// NewAccount creates Account
// &account을 리턴함으로서 새로 만들어진 account의 주소값을 반환한다.
// 늘 복사하면 프로그램 속도는 느려진다.
func NewAccount(owner string) *Account {
	account := Account{owner: owner, balance: 0}
	return &account
}

/*
	✔️ 값 타입으로 리턴하면
	func NewAccount(owner string) Account {
		return Account{owner: owner, balance: 0}
	}


	호출 시점에 Account 전체가 복사

	필드가 많아질수록 복사 비용 증가

	이후 수정 시 또 복사 발생 가능

	✔️ 포인터로 리턴하면

	주소값(8바이트)만 복사

	구조체 크기와 무관

	동일 객체를 여러 곳에서 공유 가능

	👉 그래서 구조체가 클수록 포인터 반환이 유리

*/

func (a *Account) Deposit(amount int) {
	a.balance += amount
}

// Balance of your Account
func (a Account) Balance() int {
	return a.balance
}

// Withdraw x amount from your account
func (a *Account) Withdraw(amount int) error {
	if a.balance < amount {
		return errNoMoney
	}
	a.balance -= amount
	return nil
}

// Change Owner of the Account
func (a *Account) ChangeOwner(newOwner string) {
	a.owner = newOwner
}

func (a Account) Owner() string {
	return a.owner
}

func (a Account) String() string {
	return fmt.Sprint(a.Owner(), "'s account. \nHas: ", a.Balance())
}
