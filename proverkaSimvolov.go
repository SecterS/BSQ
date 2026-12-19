package main

func proverkaSimvolov(pustaya byte, prepyatstvie byte, zapolnenie byte) bool {

	if pustaya < 32 || pustaya > 126 || prepyatstvie < 32 || prepyatstvie > 126 || zapolnenie < 32 || zapolnenie > 126 {
		return false
	}

	if pustaya != prepyatstvie && prepyatstvie != zapolnenie && zapolnenie != pustaya {
		return true
	} else {
		return false
	}
}
