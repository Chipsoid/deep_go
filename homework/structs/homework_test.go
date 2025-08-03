package main

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type Option func(*GamePerson)

func WithName(name string) func(*GamePerson) {
	return func(person *GamePerson) {
		copy(person.name[:], name)
	}
}

func WithCoordinates(x, y, z int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.x = int32(x)
		person.y = int32(y)
		person.z = int32(z)
	}
}

func WithGold(gold int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.gold = int32(gold)
	}
}

func WithMana(mana int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Устанавливаем mana в биты 0-9 (первые 10 бит)
		// Очищаем биты 0-9 и устанавливаем новое значение
		manaValue := uint32(mana & 0x3FF) // 10 бит максимум
		// Преобразуем в 3 байта
		person.manaHealth[0] = byte(manaValue & 0xFF)
		person.manaHealth[1] = (person.manaHealth[1] & 0xFC) | byte((manaValue>>8)&0x03)
	}
}

func WithHealth(health int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Устанавливаем health в биты 10-19 (следующие 10 бит)
		// Очищаем биты 10-19 и устанавливаем новое значение
		healthValue := uint32(health & 0x3FF) // 10 бит максимум
		// Преобразуем в 3 байта, начиная с бита 10
		person.manaHealth[1] = (person.manaHealth[1] & 0x03) | byte((healthValue<<2)&0xFC)
		person.manaHealth[2] = byte((healthValue >> 6) & 0x0F)
	}
}

func WithRespect(respect int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Очищаем биты 0-3 и устанавливаем новое значение respect
		person.attributes = (person.attributes &^ 0xF) | uint8(respect&0xF)
	}
}

func WithStrength(strength int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Очищаем биты 4-7 и устанавливаем новое значение strength
		person.attributes = (person.attributes &^ (0xF << 4)) | (uint8(strength&0xF) << 4)
	}
}

func WithExperience(experience int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Очищаем биты 0-3 и устанавливаем новое значение experience
		person.stats = (person.stats &^ 0xF) | uint8(experience&0xF)
	}
}

func WithLevel(level int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Очищаем биты 4-7 и устанавливаем новое значение level
		person.stats = (person.stats &^ (0xF << 4)) | (uint8(level&0xF) << 4)
	}
}

func WithHouse() func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags |= 1 << 2 // бит 2 для дома
	}
}

func WithGun() func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags |= 1 << 3 // бит 3 для оружия
	}
}

func WithFamily() func(*GamePerson) {
	return func(person *GamePerson) {
		person.flags |= 1 << 4 // бит 4 для семьи
	}
}

func WithType(personType int) func(*GamePerson) {
	return func(person *GamePerson) {
		// Очищаем биты 0-1 и устанавливаем новый тип
		person.flags = (person.flags &^ 0x3) | uint8(personType&0x3)
	}
}

const (
	BuilderGamePersonType = iota
	BlacksmithGamePersonType
	WarriorGamePersonType
)

type GamePerson struct {
	x          int32    // 4 байта - координата X
	y          int32    // 4 байта - координата Y
	z          int32    // 4 байта - координата Z
	gold       int32    // 4 байта - золото
	name       [42]byte // 42 байта - имя пользователя
	manaHealth [3]byte  // 3 байта - mana (биты 0-9) + health (биты 10-19)
	attributes uint8    // 1 байт - respect (4 бита) + strength (4 бита)
	stats      uint8    // 1 байт - experience (4 бита) + level (4 бита)
	flags      uint8    // 1 байт - флаги (дом, оружие, семья, тип игрока)
}

func NewGamePerson(options ...Option) GamePerson {
	person := GamePerson{}
	for _, option := range options {
		option(&person)
	}
	return person
}

func (p *GamePerson) Name() string {
	// Находим длину строки (до первого нулевого байта)
	length := 0
	for i := 0; i < len(p.name) && p.name[i] != 0; i++ {
		length++
	}
	return string(p.name[:length])
}

func (p *GamePerson) X() int {
	return int(p.x)
}

func (p *GamePerson) Y() int {
	return int(p.y)
}

func (p *GamePerson) Z() int {
	return int(p.z)
}

func (p *GamePerson) Gold() int {
	return int(p.gold)
}

func (p *GamePerson) Mana() int {
	// Читаем mana из битов 0-9
	manaValue := uint32(p.manaHealth[0]) | (uint32(p.manaHealth[1]&0x03) << 8)
	return int(manaValue)
}

func (p *GamePerson) Health() int {
	// Читаем health из битов 10-19
	healthValue := uint32((p.manaHealth[1]&0xFC)>>2) | (uint32(p.manaHealth[2]&0x0F) << 6)
	return int(healthValue)
}

func (p *GamePerson) Respect() int {
	return int(p.attributes & 0xF) // биты 0-3 для respect
}

func (p *GamePerson) Strength() int {
	return int((p.attributes >> 4) & 0xF) // биты 4-7 для strength
}

func (p *GamePerson) Experience() int {
	return int(p.stats & 0xF) // биты 0-3 для experience
}

func (p *GamePerson) Level() int {
	return int((p.stats >> 4) & 0xF) // биты 4-7 для level
}

func (p *GamePerson) HasHouse() bool {
	return (p.flags & (1 << 2)) != 0
}

func (p *GamePerson) HasGun() bool {
	return (p.flags & (1 << 3)) != 0
}

func (p *GamePerson) HasFamilty() bool {
	return (p.flags & (1 << 4)) != 0
}

func (p *GamePerson) Type() int {
	return int(p.flags & 0x3) // биты 0-1 для типа игрока
}

func TestGamePerson(t *testing.T) {
	assert.LessOrEqual(t, unsafe.Sizeof(GamePerson{}), uintptr(64))

	const x, y, z = math.MinInt32, math.MaxInt32, 0
	const name = "aaaaaaaaaaaaa_bbbbbbbbbbbbb_cccccccccccccc"
	const personType = BuilderGamePersonType
	const gold = math.MaxInt32
	const mana = 1000
	const health = 1000
	const respect = 10
	const strength = 10
	const experience = 10
	const level = 10

	options := []Option{
		WithName(name),
		WithCoordinates(x, y, z),
		WithGold(gold),
		WithMana(mana),
		WithHealth(health),
		WithRespect(respect),
		WithStrength(strength),
		WithExperience(experience),
		WithLevel(level),
		WithHouse(),
		WithFamily(),
		WithType(personType),
	}

	person := NewGamePerson(options...)
	assert.Equal(t, name, person.Name())
	assert.Equal(t, x, person.X())
	assert.Equal(t, y, person.Y())
	assert.Equal(t, z, person.Z())
	assert.Equal(t, gold, person.Gold())
	assert.Equal(t, mana, person.Mana())
	assert.Equal(t, health, person.Health())
	assert.Equal(t, respect, person.Respect())
	assert.Equal(t, strength, person.Strength())
	assert.Equal(t, experience, person.Experience())
	assert.Equal(t, level, person.Level())
	assert.True(t, person.HasHouse())
	assert.True(t, person.HasFamilty())
	assert.False(t, person.HasGun())
	assert.Equal(t, personType, person.Type())
}
