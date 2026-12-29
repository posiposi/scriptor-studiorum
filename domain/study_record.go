package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

const (
	maxStudyRecordNameLength = 100
	maxStudyMemoLength       = 2000
	minStudyMinutes          = 1
	maxStudyMinutes          = 24 * 60
)

// TODO: 個別エラー定義の別手法を検討すること
var (
	ErrStudyRecordNameRequired = errors.New("学習名を入力してください")
	ErrStudyRecordNameTooLong  = errors.New("学習名は100文字以内で入力してください")
	ErrStudyDateInFuture       = errors.New("学習日に未来の日付は指定できません")
	ErrStudyDateTooOld         = errors.New("学習日は1900年1月1日以降の日付を入力してください")
	ErrStudyDurationOutOfRange = errors.New("学習時間は1〜1440分で入力してください")
	ErrStudyMemoTooLong        = errors.New("メモは2000文字以内で入力してください")
	ErrCategoryNotFound        = errors.New("選択した分野は存在しません")
	ErrStudyRecordNotFound     = errors.New("学習記録が見つかりません")
)

var japanTime = time.FixedZone("Asia/Tokyo", 9*60*60)

var minStudyDate = time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)

type StudyRecord struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	CategoryID uuid.UUID
	Name       StudyRecordName
	StudiedOn  StudyDate
	Duration   StudyDuration
	Memo       StudyMemo
}

type StudyRecordName struct {
	value string
}

func NewStudyRecordName(s string) (StudyRecordName, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return StudyRecordName{}, ErrStudyRecordNameRequired
	}
	if utf8.RuneCountInString(s) > maxStudyRecordNameLength {
		return StudyRecordName{}, ErrStudyRecordNameTooLong
	}

	return StudyRecordName{value: s}, nil
}

func RestoreStudyRecordName(s string) StudyRecordName {
	return StudyRecordName{value: s}
}

func (n StudyRecordName) String() string {
	return n.value
}

// 日付だけを表すため UTC の 0 時で持つ
type StudyDate struct {
	value time.Time
}

func NewStudyDate(studiedOn, now time.Time) (StudyDate, error) {
	d := truncateToDate(studiedOn)
	if d.Before(minStudyDate) {
		return StudyDate{}, ErrStudyDateTooOld
	}
	if d.After(TodayInJapan(now)) {
		return StudyDate{}, ErrStudyDateInFuture
	}

	return StudyDate{value: d}, nil
}

func RestoreStudyDate(t time.Time) StudyDate {
	return StudyDate{value: truncateToDate(t)}
}

func (d StudyDate) Time() time.Time {
	return d.value
}

func TodayInJapan(now time.Time) time.Time {
	return truncateToDate(now.In(japanTime))
}

func truncateToDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

type StudyDuration struct {
	minutes int
}

func NewStudyDuration(minutes int) (StudyDuration, error) {
	if minutes < minStudyMinutes || minutes > maxStudyMinutes {
		return StudyDuration{}, ErrStudyDurationOutOfRange
	}

	return StudyDuration{minutes: minutes}, nil
}

func RestoreStudyDuration(minutes int) StudyDuration {
	return StudyDuration{minutes: minutes}
}

func (d StudyDuration) Minutes() int {
	return d.minutes
}

type StudyMemo struct {
	value string
}

func NewStudyMemo(s string) (StudyMemo, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxStudyMemoLength {
		return StudyMemo{}, ErrStudyMemoTooLong
	}

	return StudyMemo{value: s}, nil
}

func RestoreStudyMemo(s string) StudyMemo {
	return StudyMemo{value: s}
}

func (m StudyMemo) String() string {
	return m.value
}
