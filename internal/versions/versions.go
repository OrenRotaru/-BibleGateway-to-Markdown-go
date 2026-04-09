// Package versions lists the BibleGateway English Bible version codes
// supported by bg2md-go. These codes are the `version=` query parameter
// values accepted by https://www.biblegateway.com/passage/.
package versions

import "strings"

// English is the set of English-language version codes supported.
// Taken from BibleGateway's English version dropdown.
var English = []string{
	"KJ21", "ASV", "AMP", "AMPC", "BRG", "CSB", "CSBA", "CEB", "CJB", "CEV",
	"DARBY", "DLNT", "DRA", "ERV", "EASY", "EHV", "ESV", "ESVUK", "EXB",
	"GNV", "GW", "GNT", "HCSB", "ICB", "ISV", "PHILLIPS", "JUB", "KJV",
	"AKJV", "LSB", "LEB", "TLB", "MSG", "MEV", "MOUNCE", "NOG", "NABRE",
	"NASB", "NASB1995", "NCB", "NCV", "NET", "NIRV", "NIV", "NIVUK", "NKJV",
	"NLV", "NLT", "NMB", "NRSVA", "NRSVACE", "NRSVCE", "NRSVUE", "NTFE",
	"OJB", "RGT", "RSV", "RSVCE", "TLV", "VOICE", "WEB", "WE", "WYC", "YLT",
}

// IsValid returns true if code is a known English version (case-insensitive).
func IsValid(code string) bool {
	up := strings.ToUpper(code)
	for _, v := range English {
		if v == up {
			return true
		}
	}
	return false
}
