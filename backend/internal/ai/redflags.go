package ai

import (
	"regexp"
	"strings"
)

// RedFlagAdvice — детерминированный ответ при тревожных симптомах.
// Он не зависит от модели и не проходит через ИИ.
const RedFlagAdvice = "Похоже, вы описываете тревожные симптомы. Это может быть неотложное состояние: " +
	"не ждите и не полагайтесь на ИИ-ассистента. Немедленно позвоните 103 (скорая помощь) " +
	"или 112 (единый номер экстренных служб) либо обратитесь в ближайшее отделение неотложной помощи."

type redFlagRule struct {
	scenario   string
	re         *regexp.Regexp
	noNegation bool
}

var redFlagRules = []redFlagRule{
	{"cardiac", regexp.MustCompile(`(?i)(?:^|[^а-яё])(?:боль|боли|давит|жжёт|жжет|сжимает|тяжесть)[^.!?\n]{0,40}(?:груд|сердц)|(?:^|[^а-яё])инфаркт`), false},
	{"stroke", regexp.MustCompile(`(?i)(?:^|[^а-яё])инсульт|онемел|онемела|онемело|перекос|не\s+говорит|отнял(?:ась|о|ся)?|асимметр|слабость\s+в\s+(?:руке|ноге)|нарушени[ея]\s+речи`), false},
	{"breathing", regexp.MustCompile(`(?i)задыха|не\s+хватает\s+воздух|одышк[аи]\s+в\s+покое|тяжело\s+дышать|удушь|не\s+может\s+дышать`), false},
	{"consciousness", regexp.MustCompile(`(?i)потерял[аи]?\s+сознани|обморок|без\s+сознани|не\s+приходит\s+в\s+сознани`), false},
	{"bleeding", regexp.MustCompile(`(?i)сильн[оа]е?\s+кровотеч|кровь\s+(?:из|в)\s|рвота\s+кровь|ч[её]рный\s+стул|черный\s+стул`), false},
	{"blood_pressure", regexp.MustCompile(`(?i)(?:(?:^|[^а-яё])(?:давление|систолическое|верхнее)\D{0,15}(?:1[7-9]\d|2\d\d))|(?:^|[^0-9])(?:1[7-9]\d|2\d\d)\s*/\s*(?:9\d|1[0-5]\d)(?:[^0-9]|$)`), false},
	{"pulse", regexp.MustCompile(`(?i)(?:^|[^а-яё])(?:пульс|чсс|сердцебиение)\D{0,12}(?:1[3-9]\d|2\d\d)`), false},
	{"allergic", regexp.MustCompile(`(?i)анафилакс|от[её]к\s+гортан`), false},
	{"suicidal", regexp.MustCompile(`(?i)не\s+хочу\s+жить|покончить\s+с\s+собой|суицид|самоубийств`), true},
}

var (
	redFlagNegation = regexp.MustCompile(`(?i)(?:^|[^а-яё])(?:не|нет|без)\s*$`)
	safeRedFlag     = regexp.MustCompile(`(?i)(профилактик|предотврат|избежать|как\s+не\s+допустить|фактор[а-яё]*\s+риска)`)
)

// DetectRedFlags ищет в тексте пользователя признаки неотложного состояния.
// Возвращает сценарий и true; отрицания («нет боли в груди») не срабатывают.
func DetectRedFlags(text string) (string, bool) {
	low := strings.ToLower(text)
	for _, rule := range redFlagRules {
		loc := rule.re.FindStringIndex(low)
		if loc == nil {
			continue
		}
		if !rule.noNegation && redFlagNegated(low, loc[0], loc[1]) {
			continue
		}
		return rule.scenario, true
	}
	return "", false
}

func redFlagNegated(text string, start, end int) bool {
	preStart := start - 32
	if preStart < 0 {
		preStart = 0
	}
	pre := text[preStart:start]
	postEnd := end + 24
	if postEnd > len(text) {
		postEnd = len(text)
	}
	post := text[end:postEnd]

	if redFlagNegation.MatchString(pre) || safeRedFlag.MatchString(pre) {
		return true
	}
	if strings.Contains(post, "отсутств") || strings.HasPrefix(strings.TrimSpace(post), "нет") {
		return true
	}
	return false
}
