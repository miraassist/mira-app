module github.com/miraassist/mira-app/techo5-addon

go 1.27.0

require github.com/HuskerMinion/techo5/echod v0.0.0

// The TECHO5 repository is checked out beside this one; its add-on client is not published as a
// module of its own.
replace github.com/HuskerMinion/techo5/echod => ../../techo5/echod
