package urlparserv2

import "github.com/pt9912/odata-recorder/src/hexagon/model"

// PruefeToken ruft die Token-Prüfung für den Grenztest auf.
func PruefeToken(wert string) (model.URLUrsache, bool) { return pruefeToken(wert) }
