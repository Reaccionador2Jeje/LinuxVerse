package lde

import (
	"path/filepath"
	"testing"
)

func TestStarterEntitiesPersist(t *testing.T) {
	path:=filepath.Join(t.TempDir(),"lde.json")
	s,err:=Open(path);if err!=nil{t.Fatal(err)}
	if got:=len(s.Entities());got<5{t.Fatalf("expected starter entities, got %d",got)}
	reopened,err:=Open(path);if err!=nil{t.Fatal(err)}
	if got:=len(reopened.Entities());got!=len(s.Entities()){t.Fatalf("entity count changed after reopen: %d",got)}
}

func TestCollaborativeProjectPlanningAndAssignment(t *testing.T) {
	s,err:=Open(filepath.Join(t.TempDir(),"lde.json"));if err!=nil{t.Fatal(err)}
	p,err:=s.CreateProject("VerseStorage","Build a storage service")
	if err!=nil{t.Fatal(err)}
	p,err=s.PlanProject(p.ID,[]Task{
		{Title:"Research storage options",Description:"Compare open storage architectures",Capability:CapabilityResearch},
		{Title:"Develop service API",Description:"Design a service API contract",Capability:CapabilityDevelopment},
		{Title:"Validate compatibility",Description:"Create integration test scenarios",Capability:CapabilityTesting},
	})
	if err!=nil{t.Fatal(err)}
	p,err=s.AssignTasks(p.ID);if err!=nil{t.Fatal(err)}
	for _,task:=range p.Tasks {if task.Assignee=="" || task.Status!="assigned"{t.Errorf("task was not assigned: %+v",task)}}
}

func TestRejectInvalidTaskCapability(t *testing.T) {
	s,err:=Open(filepath.Join(t.TempDir(),"lde.json"));if err!=nil{t.Fatal(err)}
	p,err:=s.CreateProject("Test","Test project");if err!=nil{t.Fatal(err)}
	_,err=s.PlanProject(p.ID,[]Task{{Title:"Bad",Description:"Bad capability",Capability:"shell"}})
	if err==nil{t.Fatal("expected invalid capability to be rejected")}
}
