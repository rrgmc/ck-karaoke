package demo

import "github.com/rrgmc/ck-karaoke/catalog"

const (
	english    = 1
	portuguese = 2
	firstID    = 90001
)

// invented is the demo's song list. Every title and artist is made up, so the
// demo needs no permission from anybody and is never taken for a real list.
var invented = []struct {
	artist string
	lan    int
	titles []string
}{
	{"Captain Teaspoon", english, []string{
		"ANCHORS IN MY COFFEE", "SAIL THE KITCHEN SINK", "THE BISCUIT TIDE", "SEVEN SPOONS DEEP"}},
	{"Nora Quillfeather", english, []string{
		"LETTERS TO A LAMPPOST", "INKBLOT WALTZ", "PAPER BOATS IN APRIL", "THE LIBRARIAN'S SECRET"}},
	{"Otto and the Elevators", english, []string{
		"GOING UP, COMING DOWN", "STUCK BETWEEN FLOORS", "PRESS EVERY BUTTON", "13TH FLOOR SHUFFLE"}},
	{"Seven Left Socks", english, []string{
		"WHERE DID THE OTHER ONE GO", "TUMBLE DRY MY HEART", "7 LEFT SOCKS THEME", "LAUNDRY DAY PARADE"}},
	{"The Borrowed Umbrellas", english, []string{
		"RAIN ON A TUESDAY BUS", "KEEP IT UNTIL SPRING", "PUDDLE JUMPING CHAMPION", "UPSIDE DOWN CLOUDS"}},
	{"The Polite Volcanoes", english, []string{
		"EXCUSE MY LAVA", "ASHES AND GOOD MANNERS", "QUIET ERUPTION", "YOU MAY WANT TO STEP BACK"}},
	{"Banda Sofá Azul", portuguese, []string{
		"ALMOFADA NO CHÃO", "CADÊ O CONTROLE REMOTO", "ÚLTIMA PIPOCA", "SONECA DE DOMINGO"}},
	{"Dona Berinjela", portuguese, []string{
		"FEIRA DE QUINTA", "O TOMATE CIUMENTO", "ÁGUA NA PANELA", "RECEITA DE SAUDADE NENHUMA"}},
	{"Os Guarda-Chuvas Falantes", portuguese, []string{
		"CONVERSA NO PONTO DE ÔNIBUS", "GAROA COM BISCOITO", "ESQUECIDO NO TÁXI", "BOM DIA, NUVEM"}},
	{"Zeca do Abacaxi", portuguese, []string{
		"COROA DE FRUTA", "PÉ DE MEIA NA PRAIA", "FORRÓ DO LIQUIDIFICADOR", "3 CAROÇOS E UM SONHO"}},
}

// Songs is the demo's song list.
func Songs() []catalog.Song {
	names := map[int]string{english: "English", portuguese: "Portuguese"}
	var out []catalog.Song
	for _, a := range invented {
		for _, title := range a.titles {
			out = append(out, catalog.Song{
				ID: firstID + len(out), Title: title, Artist: a.artist,
				Language: names[a.lan], LanType: a.lan,
			})
		}
	}
	return out
}

// lyrics are the lines every demo song shows, by language, two at a time.
var lyrics = map[int][]string{
	english: {
		"This is a song nobody wrote", "sung by a band that never was",
		"The machine is only pretending", "but the buttons are real enough",
		"Turn the key up, turn it down", "nothing here can go wrong",
	},
	portuguese: {
		"Esta música ninguém escreveu", "e a banda nunca existiu",
		"O aparelho é de mentirinha", "mas os botões são de verdade",
		"Sobe o tom, desce o tom", "aqui nada pode dar errado",
	},
}
