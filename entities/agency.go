package entities

type Agency struct {
	Id               string
	Name             string
	Address          string
	PhoneNumber      string
	DateofMembership string
	CountOfEmployee  uint16
	Region           string
}

type AgenciesData struct {
	Agencies []Agency
}
