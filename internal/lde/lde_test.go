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

func TestContributionReviewWorkflow(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "lde.json"))
	if err != nil { t.Fatal(err) }
	p, err := s.CreateProject("Service", "Build a service")
	if err != nil { t.Fatal(err) }
	p, err = s.PlanProject(p.ID, []Task{{Title:"Implement API",Description:"Prepare an API patch",Capability:CapabilityDevelopment}})
	if err != nil { t.Fatal(err) }
	p, err = s.AssignTasks(p.ID)
	if err != nil { t.Fatal(err) }
	item, err := s.SubmitContribution(p.ID,p.Tasks[0].ID,p.Tasks[0].Assignee,"API proposal","design","A reviewed API design artifact.")
	if err != nil { t.Fatal(err) }
	if _, err := s.ReviewContribution(item.ID,item.Author,"approve","Looks good"); err == nil { t.Fatal("author must not review own contribution") }
	reviewer := "debian"
	if item.Author == reviewer { reviewer = "ubuntu" }
	reviewed, err := s.ReviewContribution(item.ID,reviewer,"approve","Meets the project requirements.")
	if err != nil { t.Fatal(err) }
	if reviewed.Status != "accepted" { t.Fatalf("expected accepted status, got %s",reviewed.Status) }
	reopened, err := Open(filepath.Join(filepath.Dir(s.path),"lde.json"))
	if err != nil { t.Fatal(err) }
	if got:=len(reopened.Contributions(p.ID)); got!=1 { t.Fatalf("expected persisted contribution, got %d",got) }
}

func TestContributionRequiresAssignedAuthorAndBoundedBody(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(),"lde.json"))
	if err != nil { t.Fatal(err) }
	p, err := s.CreateProject("Review","Review project")
	if err != nil { t.Fatal(err) }
	p, err = s.PlanProject(p.ID, []Task{{Title:"Research",Description:"Research options",Capability:CapabilityResearch}})
	if err != nil { t.Fatal(err) }
	if _, err := s.SubmitContribution(p.ID,p.Tasks[0].ID,"arch","Notes","research","Not assigned"); err == nil { t.Fatal("expected assignment validation") }
}

func TestContributionCanBeRevisedAfterFeedback(t *testing.T) {
	s,err:=Open(filepath.Join(t.TempDir(),"lde.json"));if err!=nil{t.Fatal(err)}
	p,err:=s.CreateProject("Revision","Revision workflow");if err!=nil{t.Fatal(err)}
	p,err=s.PlanProject(p.ID,[]Task{{Title:"Design API",Description:"Prepare API design",Capability:CapabilityDesign}});if err!=nil{t.Fatal(err)}
	p,err=s.AssignTasks(p.ID);if err!=nil{t.Fatal(err)}
	author:=p.Tasks[0].Assignee
	item,err:=s.SubmitContribution(p.ID,p.Tasks[0].ID,author,"Draft","design","Initial proposal");if err!=nil{t.Fatal(err)}
	reviewer:="ubuntu";if reviewer==author{reviewer="fedora"}
	item,err=s.ReviewContribution(item.ID,reviewer,"request-changes","Please clarify error responses");if err!=nil{t.Fatal(err)}
	item,err=s.ReviseContribution(item.ID,author,"Revised draft","Updated proposal with error response details");if err!=nil{t.Fatal(err)}
	if item.Status!="submitted" || item.Reviewer!="" {t.Fatalf("revision did not reset review state: %+v",item)}
}
