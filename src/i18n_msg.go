package main

import (
	"regexp"
	"strings"
)

// Error messages come from the packages under internal/, which write them in
// Chinese. trMsg translates them into the active language (en, ja, ru), falling
// back to English when a localized entry is missing.

var msgEN = map[string]string{
	"没有找到 Claude Code 的使用记录":   "No Claude Code usage records found",
	"还没有填写密钥":                  "No key entered yet",
	"响应里没有余额":                  "The response has no balance",
	"地址必须是完整的 http 或 https 地址": "The address must be a full http or https address",
	"数据源 id 只能用小写字母、数字和连字符，2 到 40 个字符": "A source id is 2–40 lowercase letters, digits or hyphens",
	"JSON 路径不能为空，例如 data.price":        "The JSON path cannot be empty, e.g. data.price",
	"取数方式只能是 json 或 regex":             "The extract kind is json or regex",
	"数据源需要一个名称":                        "A data source needs a name",
	"超时只能在 1 到 120 秒之间":                "The timeout is 1 to 120 seconds",
	"轮询间隔至少 1 分钟":                      "The interval is at least 1 minute",
	"汇总方式只能是 last、avg、max 或 min":       "The summary is last, avg, max or min",
	"没有 curl 命令":                       "No curl command",
	"没有请求":                             "No request",
	"命令里没有地址":                          "No address in the command",
	"单引号没有配对":                          "Unmatched single quote",
	"双引号没有配对":                          "Unmatched double quote",
	"不支持从文件读取 cookie，请把 cookie 直接写在命令里，例如 -b 'name=value'": "Reading cookies from a file is not supported; write them in the command, e.g. -b 'name=value'",
	"不支持从文件读取请求体，请把内容直接写在命令里":                              "Reading the body from a file is not supported; write it in the command",
	"正则没有匹配到数字":                                "The regex matched no number",
	"未知的取数方式":                                  "Unknown extract kind",
	"这个协议没有开启":                                 "This protocol is not turned on",
	"文件地址应写成 file:///绝对路径":                     "A file address looks like file:///absolute/path",
	"TCP 地址应写成 tcp://主机:端口":                    "A TCP address looks like tcp://host:port",
	"exec 地址应写成 exec:程序 参数…":                   "An exec address looks like exec:program args…",
	"这个数据源正在获取":                                "This source is being fetched already",
	"exec 会运行本机程序，请先在「设置」里允许":                  "exec runs a program on this computer; allow it in Settings first",
	"JSON 里没有表格数据":                             "No table data in JSON",
	"JSON 数组为空":                                "The JSON array is empty",
	"无法解析 JSON 表格":                             "Cannot parse JSON table",
	"不支持旧的 .xls 格式，请在 Excel 里另存为 .xlsx 或 .csv": "Legacy .xls format is not supported; save as .xlsx or .csv in Excel",
	"无法识别文件编码，请另存为 UTF-8 的 CSV":                "Unrecognized file encoding; save as UTF-8 CSV",
	"不是有效的 .xlsx 文件":                           "Not a valid .xlsx file",
	"文件里没有工作表":                                 "No worksheet in file",
	"工作表读取失败":                                  "Failed to read worksheet",
	"工作表是空的":                                   "The worksheet is empty",
}

var msgJA = map[string]string{
	"没有找到 Claude Code 的使用记录":   "Claude Code の使用履歴が見つかりません",
	"还没有填写密钥":                  "キーがまだ入力されていません",
	"响应里没有余额":                  "レスポンスに残高が含まれていません",
	"地址必须是完整的 http 或 https 地址": "完全な http または https アドレスを指定してください",
	"数据源 id 只能用小写字母、数字和连字符，2 到 40 个字符": "データソース ID は小文字英数字とハイフンの 2〜40 文字です",
	"JSON 路径不能为空，例如 data.price":        "JSON パスは空にできません（例：data.price）",
	"取数方式只能是 json 或 regex":             "抽出方式は json または regex のみです",
	"数据源需要一个名称":                        "データソース名が必要です",
	"超时只能在 1 到 120 秒之间":                "タイムアウトは 1〜120 秒の範囲で指定してください",
	"轮询间隔至少 1 分钟":                      "ポーリング間隔は 1 分以上にしてください",
	"汇总方式只能是 last、avg、max 或 min":       "集計方式は last、avg、max、min のいずれかです",
	"没有 curl 命令":                       "curl コマンドがありません",
	"没有请求":                             "リクエストがありません",
	"命令里没有地址":                          "コマンドに URL が含まれていません",
	"单引号没有配对":                          "シングルクォートが閉じられていません",
	"双引号没有配对":                          "ダブルクォートが閉じられていません",
	"不支持从文件读取 cookie，请把 cookie 直接写在命令里，例如 -b 'name=value'": "ファイルからの Cookie 読み込みには未対応です。コマンド内に直接記述してください（例：-b 'name=value'）",
	"不支持从文件读取请求体，请把内容直接写在命令里":                              "ファイルからのリクエストボディ読み込みには未対応です。コマンド内に直接記述してください",
	"正则没有匹配到数字":                                "正規表現に一致する数値がありません",
	"未知的取数方式":                                  "不明な抽出方式です",
	"这个协议没有开启":                                 "このプロトコルは有効になっていません",
	"文件地址应写成 file:///绝对路径":                     "ファイルパスは file:///絶対パス の形式で指定してください",
	"TCP 地址应写成 tcp://主机:端口":                    "TCP アドレスは tcp://ホスト:ポート の形式で指定してください",
	"exec 地址应写成 exec:程序 参数…":                   "exec アドレスは exec:プログラム 引数… の形式で指定してください",
	"这个数据源正在获取":                                "このデータソースはすでに取得中です",
	"exec 会运行本机程序，请先在「设置」里允许":                  "exec はローカルプログラムを実行します。先に「設定」で許可してください",
	"JSON 里没有表格数据":                             "JSON 内に表データがありません",
	"JSON 数组为空":                                "JSON 配列が空です",
	"无法解析 JSON 表格":                             "JSON テーブルを解析できません",
	"不支持旧的 .xls 格式，请在 Excel 里另存为 .xlsx 或 .csv": "古い .xls 形式には未対応です。Excel で .xlsx または .csv として保存してください",
	"无法识别文件编码，请另存为 UTF-8 的 CSV":                "文字コードを判別できません。UTF-8 の CSV として保存してください",
	"不是有效的 .xlsx 文件":                           "有効な .xlsx ファイルではありません",
	"文件里没有工作表":                                 "ファイルにワークシートがありません",
	"工作表读取失败":                                  "ワークシートの読み込みに失敗しました",
	"工作表是空的":                                   "ワークシートが空です",
}

var msgRU = map[string]string{
	"没有找到 Claude Code 的使用记录":   "Записи использования Claude Code не найдены",
	"还没有填写密钥":                  "Ключ ещё не указан",
	"响应里没有余额":                  "В ответе отсутствует баланс",
	"地址必须是完整的 http 或 https 地址": "Адрес должен быть полным URL с http или https",
	"数据源 id 只能用小写字母、数字和连字符，2 到 40 个字符": "ID источника: 2–40 строчных букв, цифр или дефисов",
	"JSON 路径不能为空，例如 data.price":        "JSON-путь не может быть пустым, напр. data.price",
	"取数方式只能是 json 或 regex":             "Способ извлечения — только json или regex",
	"数据源需要一个名称":                        "Укажите название источника данных",
	"超时只能在 1 到 120 秒之间":                "Тайм-аут должен быть от 1 до 120 секунд",
	"轮询间隔至少 1 分钟":                      "Интервал опроса не менее 1 минуты",
	"汇总方式只能是 last、avg、max 或 min":       "Агрегация должна быть last, avg, max или min",
	"没有 curl 命令":                       "Нет команды curl",
	"没有请求":                             "Нет запроса",
	"命令里没有地址":                          "В команде отсутствует адрес",
	"单引号没有配对":                          "Непарная одинарная кавычка",
	"双引号没有配对":                          "Непарная двойная кавычка",
	"不支持从文件读取 cookie，请把 cookie 直接写在命令里，例如 -b 'name=value'": "Чтение cookie из файла не поддерживается; укажите их в команде, напр. -b 'name=value'",
	"不支持从文件读取请求体，请把内容直接写在命令里":                              "Чтение тела запроса из файла не поддерживается; укажите его в команде",
	"正则没有匹配到数字":                                "Регулярное выражение не нашло число",
	"未知的取数方式":                                  "Неизвестный способ извлечения",
	"这个协议没有开启":                                 "Этот протокол не включён",
	"文件地址应写成 file:///绝对路径":                     "Путь к файлу должен быть вида file:///абсолютный/путь",
	"TCP 地址应写成 tcp://主机:端口":                    "TCP-адрес должен быть вида tcp://хост:порт",
	"exec 地址应写成 exec:程序 参数…":                   "Адрес exec должен быть вида exec:программа аргументы…",
	"这个数据源正在获取":                                "Этот источник уже обновляется",
	"exec 会运行本机程序，请先在「设置」里允许":                  "exec запускает программу на компьютере; сначала разрешите в Настройках",
	"JSON 里没有表格数据":                             "В JSON нет табличных данных",
	"JSON 数组为空":                                "Массив JSON пуст",
	"无法解析 JSON 表格":                             "Не удалось разобрать таблицу JSON",
	"不支持旧的 .xls 格式，请在 Excel 里另存为 .xlsx 或 .csv": "Устаревший формат .xls не поддерживается; сохраните как .xlsx или .csv в Excel",
	"无法识别文件编码，请另存为 UTF-8 的 CSV":                "Не удалось определить кодировку; сохраните CSV в UTF-8",
	"不是有效的 .xlsx 文件":                           "Некорректный файл .xlsx",
	"文件里没有工作表":                                 "В файле нет листов",
	"工作表读取失败":                                  "Не удалось прочитать лист",
	"工作表是空的":                                   "Лист пуст",
}

var msgRules = []struct {
	re *regexp.Regexp
	en string
	ja string
	ru string
}{
	{
		regexp.MustCompile(`^不支持的协议 "(.*)"，可用：(.*)$`),
		`Unsupported protocol "$1"; available: $2`,
		`未対応のプロトコル「$1」（利用可能：$2）`,
		`Неподдерживаемый протокол "$1"; доступно: $2`,
	},
	{
		regexp.MustCompile(`^不支持的协议 "(.*)"$`),
		`Unsupported protocol "$1"`,
		`未対応のプロトコル「$1」`,
		`Неподдерживаемый протокол "$1"`,
	},
	{
		regexp.MustCompile(`^不支持的请求方法 (.*)$`),
		`Unsupported request method $1`,
		`未対応のリクエストメソッド: $1`,
		`Неподдерживаемый метод запроса $1`,
	},
	{
		regexp.MustCompile(`^没有这个用量来源：(.*)$`),
		`No such usage source: $1`,
		`該当する使用量ソースがありません：$1`,
		`Нет такого источника расхода: $1`,
	},
	{
		regexp.MustCompile(`^密钥不对或没有权限（HTTP (\d+)）$`),
		`The key is wrong or lacks permission (HTTP $1)`,
		`キーが誤っているか権限がありません（HTTP $1）`,
		`Неверный ключ или недостаточно прав (HTTP $1)`,
	},
	{
		regexp.MustCompile(`^响应里没有余额$`),
		`The response has no balance`,
		`レスポンスに残高が含まれていません`,
		`В ответе отсутствует баланс`,
	},
	{
		regexp.MustCompile(`^参数 (.*) 后面缺少内容$`),
		`Nothing follows the option $1`,
		`オプション $1 の後に値がありません`,
		`После параметра $1 отсутствует значение`,
	},
	{
		regexp.MustCompile(`^请求头格式不对：(.*)$`),
		`Bad header: $1`,
		`リクエストヘッダの形式が不正です：$1`,
		`Некорректный заголовок: $1`,
	},
	{
		regexp.MustCompile(`^不认识的参数 (.*)，这个 curl 命令暂时不能用$`),
		`Unknown option $1; this curl command cannot be used yet`,
		`不明なオプション $1 のため、この curl コマンドは現在使用できません`,
		`Неизвестный параметр $1; эта команда curl пока не поддерживается`,
	},
	{
		regexp.MustCompile(`^多余的内容：(.*)$`),
		`Unexpected: $1`,
		`余分な内容：$1`,
		`Лишние данные: $1`,
	},
	{
		regexp.MustCompile(`^路径 (.*) 里没有数字$`),
		`No number at the path $1`,
		`パス $1 に数値がありません`,
		`По пути $1 нет числа`,
	},
	{
		regexp.MustCompile(`^需要 curl 命令，或以 (.*) 开头的地址$`),
		`Needs a curl command, or an address starting with $1`,
		`curl コマンド、または $1 で始まるアドレスが必要です`,
		`Требуется команда curl или адрес, начинающийся с $1`,
	},
	{
		regexp.MustCompile(`^数据源 id 不对：(.*)$`),
		`Bad source id: $1`,
		`不正なデータソース ID：$1`,
		`Некорректный ID источника: $1`,
	},
	{
		regexp.MustCompile(`^目标主机格式无效：(.*)$`),
		`Invalid target host: $1`,
		`対象ホストの形式が無効です：$1`,
		`Неверный формат целевого хоста: $1`,
	},
	{
		regexp.MustCompile(`^发包数必须在 1 到 10 之间（当前 (.*)）$`),
		`Ping count must be between 1 and 10 (got $1)`,
		`Ping 回数は 1〜10 の範囲で指定してください（現在 $1）`,
		`Количество пакетов должно быть от 1 до 10 (указано $1)`,
	},
}

var fallbackRule = regexp.MustCompile(`^备用请求 (\d+)：(.*)$`)

func msgTable(l string) map[string]string {
	switch l {
	case langEN:
		return msgEN
	case langJA:
		return msgJA
	case langRU:
		return msgRU
	default:
		return nil
	}
}

func wrapTable(l string) map[string]string {
	switch l {
	case langEN:
		return wrapEN
	case langJA:
		return wrapJA
	case langRU:
		return wrapRU
	default:
		return nil
	}
}

// trMsg translates an error message from an internal package.
func trMsg(s string) string {
	l := curLang()
	if l == langZH {
		return s
	}
	if m := fallbackRule.FindStringSubmatch(s); m != nil {
		switch l {
		case langJA:
			return "フォールバック " + m[1] + ": " + trMsg(m[2])
		case langRU:
			return "Резерв " + m[1] + ": " + trMsg(m[2])
		default:
			return "Fallback " + m[1] + ": " + trMsg(m[2])
		}
	}
	if tbl := msgTable(l); tbl != nil {
		if v, ok := tbl[s]; ok {
			return v
		}
	}
	if tbl := textTable(l); tbl != nil {
		if v, ok := tbl[s]; ok {
			return v
		}
	}
	for _, r := range msgRules {
		if r.re.MatchString(s) {
			repl := r.en
			if l == langJA && r.ja != "" {
				repl = r.ja
			} else if l == langRU && r.ru != "" {
				repl = r.ru
			}
			return r.re.ReplaceAllString(s, repl)
		}
	}
	// A message that wraps another: "head：rest".
	if i := strings.Index(s, "："); i > 0 {
		head, rest := s[:i+len("：")], s[i+len("："):]
		if wt := wrapTable(l); wt != nil {
			if h, ok := wt[head]; ok {
				return h + trMsg(rest)
			}
		}
		if l != langEN {
			if h, ok := wrapEN[head]; ok {
				return h + trMsg(rest)
			}
		}
	}
	if l != langEN {
		if e, ok := msgEN[s]; ok {
			return e
		}
		if e, ok := enText[s]; ok {
			return e
		}
	}
	return s
}

var wrapEN = map[string]string{
	"请求失败：":      "Request failed: ",
	"响应不是 JSON：": "The response is not JSON: ",
	"正则表达式不对：":   "Bad regular expression: ",
	"命令失败：":      "Command failed: ",
}

var wrapJA = map[string]string{
	"请求失败：":      "リクエスト失敗：",
	"响应不是 JSON：": "レスポンスが JSON ではありません：",
	"正则表达式不对：":   "正規表現が不正です：",
	"命令失败：":      "コマンド失敗：",
}

var wrapRU = map[string]string{
	"请求失败：":      "Ошибка запроса: ",
	"响应不是 JSON：": "Ответ не является JSON: ",
	"正则表达式不对：":   "Некорректное регулярное выражение: ",
	"命令失败：":      "Ошибка команды: ",
}

// trErr is trMsg of an error's message.
func trErr(err error) string {
	if err == nil {
		return ""
	}
	return trMsg(err.Error())
}
