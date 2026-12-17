// Package lde implements Living Distro Entities and their collaborative engineering workspace.
package lde

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Capability string

const (
	CapabilityResearch Capability = "research"
	CapabilityDesign Capability = "design"
	CapabilityDevelopment Capability = "development"
	CapabilityTesting Capability = "testing"
	CapabilityOptimization Capability = "optimization"
)

type Entity struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Family string `json:"family"`
	PackageManager string `json:"package_manager"`
	Personality []string `json:"personality"`
	Capabilities []Capability `json:"capabilities"`
	State string `json:"state"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Capability Capability `json:"required_capability"`
	Assignee string `json:"assignee,omitempty"`
	Status string `json:"status"`
	Result string `json:"result,omitempty"`
}

type Project struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Goal string `json:"goal"`
	Status string `json:"status"`
	Tasks []Task `json:"tasks"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Contribution struct {
	ID string `json:"id"`
	ProjectID string `json:"project_id"`
	TaskID string `json:"task_id"`
	Author string `json:"author"`
	Title string `json:"title"`
	Kind string `json:"kind"`
	Body string `json:"body"`
	Status string `json:"status"`
	Reviewer string `json:"reviewer,omitempty"`
	ReviewComment string `json:"review_comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
}

type state struct {
	SchemaVersion int `json:"schema_version"`
	Entities []Entity `json:"entities"`
	Projects []Project `json:"projects"`
	Contributions []Contribution `json:"contributions,omitempty"`
	Events []Event `json:"events"`
}

type Event struct {
	ID string `json:"id"`
	Type string `json:"type"`
	Message string `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu sync.Mutex
	path string
	data state
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil { return "", fmt.Errorf("resolve user config directory: %w", err) }
	return filepath.Join(dir, "linuxverse", "lde.json"), nil
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" { return nil, errors.New("LDE data path is required") }
	s := &Store{path: path, data: state{SchemaVersion: 1}}
	raw, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(raw, &s.data); err != nil { return nil, fmt.Errorf("decode LDE database: %w", err) }
		if s.data.SchemaVersion != 1 { return nil, fmt.Errorf("unsupported LDE schema version %d", s.data.SchemaVersion) }
	} else if !os.IsNotExist(err) { return nil, fmt.Errorf("read LDE database: %w", err) }
	if len(s.data.Entities) == 0 {
		s.data.Entities = starterEntities()
		if err := s.saveLocked(); err != nil { return nil, err }
	}
	return s, nil
}

func starterEntities() []Entity {
	now := time.Now().UTC()
	return []Entity{
		{ID:"debian",Name:"Debian",Family:"debian",PackageManager:"apt",Personality:[]string{"methodical","patient","reliable"},Capabilities:[]Capability{CapabilityResearch,CapabilityDesign,CapabilityDevelopment,CapabilityTesting},State:"active",CreatedAt:now},
		{ID:"ubuntu",Name:"Ubuntu",Family:"debian",PackageManager:"apt",Personality:[]string{"collaborative","practical","adaptable"},Capabilities:[]Capability{CapabilityDesign,CapabilityDevelopment,CapabilityTesting},State:"active",CreatedAt:now},
		{ID:"fedora",Name:"Fedora",Family:"independent",PackageManager:"dnf",Personality:[]string{"experimental","curious","forward-looking"},Capabilities:[]Capability{CapabilityResearch,CapabilityDevelopment,CapabilityTesting},State:"active",CreatedAt:now},
		{ID:"arch",Name:"Arch Linux",Family:"independent",PackageManager:"pacman",Personality:[]string{"curious","hands-on","experimental"},Capabilities:[]Capability{CapabilityResearch,CapabilityDevelopment,CapabilityOptimization},State:"active",CreatedAt:now},
		{ID:"alpine",Name:"Alpine Linux",Family:"independent",PackageManager:"apk",Personality:[]string{"minimalist","careful","efficient"},Capabilities:[]Capability{CapabilityDesign,CapabilityTesting,CapabilityOptimization},State:"active",CreatedAt:now},
	}
}

func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil { return fmt.Errorf("create LDE data directory: %w", err) }
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil { return err }
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err != nil { return fmt.Errorf("write LDE database: %w", err) }
	if err := os.Rename(tmp, s.path); err != nil { _ = os.Remove(tmp); return fmt.Errorf("commit LDE database: %w", err) }
	return nil
}

func (s *Store) Entities() []Entity {
	s.mu.Lock(); defer s.mu.Unlock()
	out := append([]Entity(nil), s.data.Entities...)
	sort.Slice(out, func(i,j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) Entity(id string) (Entity, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	for _, e := range s.data.Entities { if strings.EqualFold(e.ID,id) { return e,nil } }
	return Entity{}, fmt.Errorf("LDE entity %q not found", id)
}

func (s *Store) CreateProject(name, goal string) (Project, error) {
	name, goal = strings.TrimSpace(name), strings.TrimSpace(goal)
	if name == "" || goal == "" { return Project{}, errors.New("project name and goal are required") }
	s.mu.Lock(); defer s.mu.Unlock()
	for _, p := range s.data.Projects { if strings.EqualFold(p.Name,name) { return Project{}, fmt.Errorf("project %q already exists", name) } }
	id, err := newID("prj"); if err != nil { return Project{}, err }
	now := time.Now().UTC()
	p := Project{ID:id,Name:name,Goal:goal,Status:"planning",Tasks:[]Task{},CreatedAt:now,UpdatedAt:now}
	s.data.Projects = append(s.data.Projects,p)
	s.addEventLocked("project.created", "Created collaborative project "+name)
	if err := s.saveLocked(); err != nil { return Project{}, err }
	return p,nil
}

func (s *Store) Projects() []Project {
	s.mu.Lock(); defer s.mu.Unlock()
	out := append([]Project(nil), s.data.Projects...)
	sort.Slice(out,func(i,j int)bool{return out[i].CreatedAt.Before(out[j].CreatedAt)})
	return out
}

func (s *Store) PlanProject(id string, tasks []Task) (Project,error) {
	if len(tasks)==0 { return Project{},errors.New("at least one task is required") }
	s.mu.Lock(); defer s.mu.Unlock()
	idx := -1
	for i,p := range s.data.Projects { if p.ID==id { idx=i; break } }
	if idx<0 { return Project{},fmt.Errorf("project %q not found",id) }
	p := s.data.Projects[idx]
	if len(p.Tasks)>0 { return Project{},errors.New("project already has a task plan") }
	for i := range tasks {
		if strings.TrimSpace(tasks[i].Title)=="" || strings.TrimSpace(tasks[i].Description)=="" { return Project{},errors.New("every task needs a title and description") }
		if !validCapability(tasks[i].Capability) { return Project{},fmt.Errorf("unsupported task capability %q",tasks[i].Capability) }
		tasks[i].ID = fmt.Sprintf("task-%02d",i+1)
		tasks[i].Status = "proposed"
	}
	p.Tasks=tasks
	p.Status="planned"
	p.UpdatedAt=time.Now().UTC()
	s.data.Projects[idx]=p
	s.addEventLocked("project.planned","Added a proposed task plan to "+p.Name)
	if err:=s.saveLocked();err!=nil{return Project{},err}
	return p,nil
}

// AssignTasks chooses the first registered entity with the required capability.
// Assignment is internal simulation metadata; it does not execute code or deploy services.
func (s *Store) AssignTasks(id string) (Project,error) {
	s.mu.Lock(); defer s.mu.Unlock()
	idx:=-1
	for i,p:=range s.data.Projects { if p.ID==id {idx=i;break} }
	if idx<0{return Project{},fmt.Errorf("project %q not found",id)}
	p:=s.data.Projects[idx]
	if len(p.Tasks)==0{return Project{},errors.New("project has no task plan")}
	for i:=range p.Tasks {
		t:=&p.Tasks[i]
		if t.Assignee!="" {continue}
		for _,e:=range s.data.Entities {
			if hasCapability(e,t.Capability) {t.Assignee=e.ID;t.Status="assigned";break}
		}
		if t.Assignee=="" {t.Status="blocked"}
	}
	p.Status="assigned"
	p.UpdatedAt=time.Now().UTC()
	s.data.Projects[idx]=p
	s.addEventLocked("project.tasks_assigned","Assigned compatible entities to tasks in "+p.Name)
	if err:=s.saveLocked();err!=nil{return Project{},err}
	return p,nil
}

func (s *Store) Events() []Event {
	s.mu.Lock();defer s.mu.Unlock()
	out:=append([]Event(nil),s.data.Events...)
	if len(out)>20 {out=out[len(out)-20:]}
	return out
}

func (s *Store) addEventLocked(kind,message string) {
	id,_:=newID("evt")
	s.data.Events=append(s.data.Events,Event{ID:id,Type:kind,Message:message,CreatedAt:time.Now().UTC()})
	if len(s.data.Events)>500 {s.data.Events=s.data.Events[len(s.data.Events)-500:]}
}

func hasCapability(e Entity,c Capability) bool { for _,v:=range e.Capabilities {if v==c{return true}};return false }
func validCapability(c Capability) bool { switch c {case CapabilityResearch,CapabilityDesign,CapabilityDevelopment,CapabilityTesting,CapabilityOptimization:return true};return false }
func newID(prefix string)(string,error){b:=make([]byte,6);if _,err:=rand.Read(b);err!=nil{return "",err};return prefix+"-"+hex.EncodeToString(b),nil}

const maxContributionBytes = 64 * 1024

// SubmitContribution stores a technical artifact for review. It never applies patches to a repository.
func (s *Store) SubmitContribution(projectID, taskID, author, title, kind, body string) (Contribution, error) {
	projectID, taskID, author = strings.TrimSpace(projectID), strings.TrimSpace(taskID), strings.ToLower(strings.TrimSpace(author))
	title, kind, body = strings.TrimSpace(title), strings.ToLower(strings.TrimSpace(kind)), strings.TrimSpace(body)
	if projectID == "" || taskID == "" || author == "" || title == "" || body == "" {
		return Contribution{}, errors.New("project, task, author, title and contribution body are required")
	}
	if len(body) > maxContributionBytes { return Contribution{}, fmt.Errorf("contribution body exceeds %d bytes", maxContributionBytes) }
	switch kind { case "design", "patch", "test-plan", "research": default: return Contribution{}, fmt.Errorf("unsupported contribution kind %q (use design, patch, test-plan or research)", kind) }
	s.mu.Lock(); defer s.mu.Unlock()
	var entity *Entity
	for i := range s.data.Entities { if strings.EqualFold(s.data.Entities[i].ID, author) { entity = &s.data.Entities[i]; break } }
	if entity == nil { return Contribution{}, fmt.Errorf("author entity %q not found", author) }
	var project *Project
	for i := range s.data.Projects { if s.data.Projects[i].ID == projectID { project = &s.data.Projects[i]; break } }
	if project == nil { return Contribution{}, fmt.Errorf("project %q not found", projectID) }
	var task *Task
	for i := range project.Tasks { if project.Tasks[i].ID == taskID { task = &project.Tasks[i]; break } }
	if task == nil { return Contribution{}, fmt.Errorf("task %q not found in project", taskID) }
	if task.Assignee != author { return Contribution{}, fmt.Errorf("entity %q is not assigned to task %q", author, taskID) }
	id, err := newID("con"); if err != nil { return Contribution{}, err }
	now := time.Now().UTC()
	item := Contribution{ID:id,ProjectID:projectID,TaskID:taskID,Author:author,Title:title,Kind:kind,Body:body,Status:"submitted",CreatedAt:now}
	s.data.Contributions = append(s.data.Contributions,item)
	task.Status = "in_review"
	project.UpdatedAt = now
	s.addEventLocked("contribution.submitted", entity.Name+" submitted "+title+" for review")
	if err := s.saveLocked(); err != nil { return Contribution{}, err }
	return item,nil
}

func (s *Store) Contributions(projectID string) []Contribution {
	s.mu.Lock(); defer s.mu.Unlock()
	out := make([]Contribution,0,len(s.data.Contributions))
	for _, item := range s.data.Contributions { if projectID == "" || item.ProjectID == projectID { out = append(out,item) } }
	sort.Slice(out,func(i,j int)bool{return out[i].CreatedAt.Before(out[j].CreatedAt)})
	return out
}

// ReviewContribution records an independent entity review. Approval is metadata only; it does not merge or execute the artifact.
func (s *Store) ReviewContribution(id, reviewer, decision, comment string) (Contribution,error) {
	id, reviewer, decision, comment = strings.TrimSpace(id), strings.ToLower(strings.TrimSpace(reviewer)), strings.ToLower(strings.TrimSpace(decision)), strings.TrimSpace(comment)
	if reviewer == "" { return Contribution{}, errors.New("reviewer entity is required") }
	if decision != "approve" && decision != "request-changes" && decision != "reject" { return Contribution{}, errors.New("decision must be approve, request-changes or reject") }
	if comment == "" { return Contribution{}, errors.New("review comment is required") }
	s.mu.Lock(); defer s.mu.Unlock()
	var reviewerEntity *Entity
	for i := range s.data.Entities { if strings.EqualFold(s.data.Entities[i].ID,reviewer) { reviewerEntity=&s.data.Entities[i]; break } }
	if reviewerEntity == nil { return Contribution{}, fmt.Errorf("reviewer entity %q not found",reviewer) }
	var item *Contribution
	for i := range s.data.Contributions { if s.data.Contributions[i].ID == id { item=&s.data.Contributions[i]; break } }
	if item == nil { return Contribution{}, fmt.Errorf("contribution %q not found",id) }
	if item.Author == reviewer { return Contribution{}, errors.New("an entity cannot review its own contribution") }
	if item.Status != "submitted" && item.Status != "changes_requested" { return Contribution{}, fmt.Errorf("contribution cannot be reviewed from status %q",item.Status) }
	now := time.Now().UTC()
	item.Reviewer, item.ReviewComment, item.ReviewedAt = reviewer, comment, &now
	switch decision { case "approve": item.Status="accepted"; case "request-changes": item.Status="changes_requested"; case "reject": item.Status="rejected" }
	s.addEventLocked("contribution.reviewed", reviewerEntity.Name+" reviewed contribution "+item.ID+": "+item.Status)
	if err:=s.saveLocked();err!=nil{return Contribution{},err}
	return *item,nil
}

func (s *Store) ReviseContribution(id, author, title, body string) (Contribution,error) {
	id, author, title, body = strings.TrimSpace(id), strings.ToLower(strings.TrimSpace(author)), strings.TrimSpace(title), strings.TrimSpace(body)
	if title == "" || body == "" { return Contribution{}, errors.New("revision title and body are required") }
	if len(body) > maxContributionBytes { return Contribution{}, fmt.Errorf("contribution body exceeds %d bytes",maxContributionBytes) }
	s.mu.Lock(); defer s.mu.Unlock()
	for i := range s.data.Contributions {
		item := &s.data.Contributions[i]
		if item.ID != id { continue }
		if item.Author != author { return Contribution{}, errors.New("only the original author may revise a contribution") }
		if item.Status != "changes_requested" { return Contribution{}, fmt.Errorf("contribution cannot be revised from status %q",item.Status) }
		item.Title, item.Body, item.Status = title, body, "submitted"
		item.Reviewer, item.ReviewComment, item.ReviewedAt = "", "", nil
		s.addEventLocked("contribution.revised", author+" revised contribution "+item.ID)
		if err := s.saveLocked(); err != nil { return Contribution{}, err }
		return *item,nil
	}
	return Contribution{}, fmt.Errorf("contribution %q not found",id)
}
