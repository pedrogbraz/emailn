package campaign

import "testing"

func TestNewCampaing(t *testing.T) {
	name := "Test Name"
	content := "Test Body"
	contacts := []string{"pedro@gmail.com", "pedro2@gmail.com"}

	campaing := NewCampaign(name, content, contacts)

	if campaing.Id != "1" {
		t.Error("Expected 1", campaing.Id)
	} else if campaing.Name != "Test Name" {
		t.Error("Expected correct name", campaing.Name)
	} else if campaing.Content != "Test Body" {
		t.Error("Expected correct body", campaing.Content)
	} else if len(campaing.Contacts) != len(contacts) {
		t.Error("Expected correct contacts", campaing.Contacts)
	}
}
