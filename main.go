package main
import ("fmt";"os";"strings")
type emoji struct{ emoji, name, category string }
var emojis = []emoji{
	{"😀","grinning face","smile"}, {"😂","face with tears of joy","smile"}, {"🤣","rolling on the floor laughing","smile"}, {"😊","smiling face with smiling eyes","smile"}, {"😍","heart eyes","love"}, {"😘","face blowing a kiss","love"}, {"😎","smiling face with sunglasses","cool"}, {"😢","crying face","sad"}, {"😭","loudly crying","sad"}, {"😡","pouting face","angry"}, {"🔥","fire","popular"}, {"⭐","star","star"}, {"❤️","red heart","love"}, {"💀","skull","death"}, {"✅","check mark","check"}, {"❌","cross mark","cross"}, {"👍","thumbs up","yes"}, {"👎","thumbs down","no"}, {"🎉","party popper","party"}, {"🚀","rocket","space"}, {"💡","light bulb","idea"}, {"📚","books","study"}, {"💻","laptop","computer"}, {"🔧","wrench","tool"}, {"🐛","bug","animal"}, {"🐱","cat face","animal"}, {"🐶","dog face","animal"}, {"☕","hot beverage","drink"}, {"🍕","pizza","food"}, {"🍺","beer mug","drink"}, {"🌍","globe","world"}, {"☀️","sun","weather"}, {"🌙","moon","night"}, {"⚡","high voltage","zap"}, {"💧","droplet","water"}, {"🎵","musical note","music"}, {"🎸","guitar","music"}, {"🏆","trophy","achievement"}, {"👑","crown","royal"}, {"🔑","key","key"}, {"📌","pushpin","pin"}, {"✉️","envelope","mail"}, {"📦","package","box"}, {"🛠️","hammer and wrench","tool"}, {"🗑️","wastebasket","delete"}, {"🔍","magnifying glass","search"}, {"🔒","lock","security"}, {"🔄","arrows clockwise","refresh"}, {"💾","floppy disk","save"}, {"📝","memo","note"}, {"⚙️","gear","settings"}, {"📊","chart","data"}, {"🔗","link","link"}, {"🧪","test tube","science"}, {"💎","gem stone","diamond"}, {"🎯","bullseye","goal"}, {"🧠","brain","mind"}, {"👁️","eye","view"}, {"📡","satellite antenna","signal"}, {"⌛","hourglass","time"}, {"🎁","wrapped gift","gift"}, {"✂️","scissors","cut"}, {"📁","file folder","folder"}, {"🔔","bell","notification"}, {"🤖","robot","ai"}, {"📈","chart increasing","growth"}, {"🗿","moai","stone"}, {"🎲","game die","game"}, {"🧩","puzzle piece","puzzle"}, {"🔨","hammer","tool"}, {"🪴","potted plant","plant"}, {"☁️","cloud","cloud"}, {"🍀","four leaf clover","luck"}, {"🎨","artist palette","art"},
}
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr,"Usage: emoji-find <query>"); os.Exit(1) }
	q := strings.ToLower(strings.Join(os.Args[1:], " "))
	// Check for exact match first
	for _, e := range emojis {
		if strings.ToLower(e.name) == q || e.category == q { fmt.Println(`{"emoji":"`+e.emoji+`","name":"`+e.name+`","query":"`+q+`"}`); return }
	}
	// Partial match
	var results []emoji
	for _, e := range emojis {
		if strings.Contains(strings.ToLower(e.name), q) || strings.Contains(e.category, q) { results = append(results, e) }
	}
	if len(results) == 0 { fmt.Println(`{"error":"no emoji found for '`+q+`'"}`); return }
	if len(results) == 1 { fmt.Println(`{"emoji":"`+results[0].emoji+`","name":"`+results[0].name+`","query":"`+q+`"}`); return }
	fmt.Println(`{"results":[`)
	for i, e := range results {
		if i > 0 { fmt.Println(",") }
		fmt.Printf(`{"emoji":"%s","name":"%s"}`, e.emoji, e.name)
	}
	fmt.Println(`],"query":"`+q+`","count":`+fmt.Sprintf("%d", len(results))+`}`)
}
