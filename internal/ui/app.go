package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/devscope/devscope/internal/cfutil"
	"github.com/devscope/devscope/internal/collectors"
	"github.com/devscope/devscope/internal/config"
	"github.com/devscope/devscope/internal/core"
	"github.com/devscope/devscope/internal/jenkinsutil"
	"github.com/devscope/devscope/internal/nginxutil"
	"github.com/devscope/devscope/internal/ngrokutil"
	"github.com/mattn/go-runewidth"
)

type tickMsg struct{}

type App struct {
	store       *core.StateStore
	cfg         *config.Config
	snapshot    core.Snapshot
	view        View
	cursor      int
	filter      string
	filterOn    bool
	filterInput string
	pendingOnly bool // `p` no dashboard: só projetos com pendência de git

	helpOn     bool
	helpScroll int
	helpTab    int

	themeOn bool

	userCfgOn     bool
	userCfgPath   string
	userCfgMsg    string
	userCfgDirty  bool
	userCfgPrefs  config.UserPrefs
	userCfgAIs    []string
	userCfgField  int
	userCfgCursor int
	userCfgScroll int

	userCfgConfirmReset bool

	aiPickerOn   bool
	aiPickerOpts []string
	aiPickerIdx  int
	aiPickerPath string

	// Histórico das métricas do host para as sparklines do dashboard.
	hostCPUHist   sparkHistory
	hostRAMHist   sparkHistory
	hostDiskHist  sparkHistory
	themeCursor   int
	themePrevious string // restore on esc

	selectedProject *core.Project
	// Módulos relevantes para o projeto aberto (module_caps.go). showAllModules
	// é o escape: `t` traz de volta os que a sondagem deixou de fora.
	moduleCaps     moduleCaps
	showAllModules bool
	tab            Tab
	tabCursor      int
	gitFocus       gitFocus
	// Gaveta do Git (git_drawer.go): log de comandos e stashes deixaram de ser
	// caixas permanentes no rodapé e passaram a aparecer sob demanda.
	gitDrawer                   gitDrawer
	gitStashCursor              int
	gitSubview                  gitSubview
	gitCommitReturnTo           gitSubview
	gitBranchCursor             int
	gitBranchScroll             int
	gitCommitCursor             int
	gitCommitScroll             int
	gitFileCursor               int
	gitFileTreeCursor           int
	gitFileScroll               int
	gitWTDiffScroll             int
	gitWTDiffHScroll            int
	gitListViewportOverride     int
	gitBranchColOverride        int
	gitCommitColOverride        int
	gitViewBranch               string
	gitWTDiff                   string
	gitWTDiffFile               string
	gitWTDiffConflict           bool
	gitActivity                 []string
	gitCommandLog               []gitCmdLogEntry
	gitCmdLogScroll             int
	gitCmdLogCursor             int
	gitCmdLogRelY               int
	gitCmdLogOffsetX            int
	gitCmdLogLinks              []gitCmdLogLink
	gitBranchCommits            []core.GitCommit
	gitBranchLoading            bool
	gitSelectedCommit           core.GitCommit
	gitCommitFiles              []core.GitCommitFileChange
	gitCommitFilesLoading       bool
	gitCommitFileCursor         int
	gitCommitTreeCursor         int
	gitCommitFileScroll         int
	gitCommitCollapsed          map[string]bool
	gitCommitFileOpen           bool
	gitBranchFilterOn           bool
	gitBranchFilterInput        string
	gitBranchFilter             string
	gitSelectedCommits          map[string]bool
	gitCommitSelectAnchor       int
	gitCherryPickBuffer         []string
	gitCherryPickMarked         map[string]bool
	gitCherryPickActive         bool
	gitCherryPickSourceBranch   string
	gitStatusMsg                string
	gitActionLoading            bool
	gitPromptOn                 bool
	gitPromptKind               gitPromptKind
	gitPromptInput              string
	gitPromptCursor             int
	gitPromptBranch             string
	gitComposeOn                bool
	gitComposeMsg               string
	gitComposeEdit              editorState
	gitComposeFocus             gitComposeFocus
	dockerAddOn                 bool
	dockerAddStep               dockerAddStep
	dockerAddQuery              string
	dockerAddCursor             int
	dockerAddResults            []collectors.DockerHubRepo
	dockerAddPage               int
	dockerAddHasMore            bool
	dockerAddImage              string
	dockerAddResultsFocus       dockerAddResultsFocus
	dockerAddEdit               string
	dockerAddEditState          editorState
	dockerAddFocus              dockerAddFocus
	dockerAddSearchFocus        dockerAddSearchFocus
	dockerAddLoading            bool
	dockerAddComposeSource      string
	dockerAddDetailsCache       map[string]collectors.DockerHubDetails
	dockerAddDetailsName        string
	dockerAddDetailsLoading     bool
	dockerAddDetailsSeq         int
	dockerAddDetailsScroll      int
	dockerAddTags               []collectors.DockerHubTag
	dockerAddTagsRepo           string
	dockerAddTagsLoading        bool
	dockerAddTagCursor          int
	dockerAddTagsScroll         int
	gitConfirmOn                bool
	gitConfirmAction            string
	gitConfirmBranch            string
	gitConflictOn               bool
	gitConflictKind             string
	gitConflictOurs             string
	gitConflictTheirs           string
	gitBranchLoadGen            int
	gitWTRefreshGen             int
	gitWTRefreshing             bool
	gitLastWTRefresh            time.Time
	gitRenderCache              *core.GitInfo
	gitMarkedBranch             string
	gitBranches                 []core.GitBranch
	gitBranchDenylist           map[string]struct{}
	cursorPath                  string // projeto sob o cursor da tela inicial
	hubArea                     int
	hubTab                      Tab
	overviewDetail              bool // Visão Geral completa no lugar das áreas
	dashboardSubview            dashboardSubview
	portsList                   []portRow
	portsLoading                bool
	portsCursor                 int
	portsScroll                 int
	portsStatus                 string
	portsConfirm                bool
	relaxGame                   relaxGame
	relaxReturnView             View
	relaxCube                   relaxCubeState
	relaxAst                    relaxAsteroidState
	relaxCat                    relaxCatState
	relaxSky                    relaxSkyState
	relaxGalaxy                 relaxGalaxyState
	relaxMoon                   relaxMoonState
	relaxLeaves                 relaxFallState
	relaxPetals                 relaxFallState
	relaxTree                   relaxTreeState
	relaxNeb                    relaxNebulaState
	relaxBh                     relaxBlackHoleState
	relaxFire                   relaxFireState
	relaxCoffee                 relaxCoffeeState
	relaxSea                    relaxSeaState
	relaxBurst                  relaxBurstState
	relaxFox                    relaxFoxState
	relaxTetris                 relaxTetrisState
	relaxSword                  relaxSwordState
	relaxHg                     relaxHourglassState
	relaxJp                     relaxJackpotState
	relaxV4                     relaxV4State
	relaxDragon                 relaxDragonState
	relaxSmoke                  relaxSmokeState
	relaxEng                    relaxEngine
	relaxPending                relaxGame
	relaxPendingOn              bool
	projectShellExitErr         string
	gitCommitFullMsg            string
	gitCommitMsgScroll          int
	gitCommitMsgCursor          int
	gitCommitDetailFocus        gitCommitDetailFocus
	gitCommitDiff               string
	gitCommitDiffLoading        bool
	gitCommitDiffScroll         int
	gitCommitDiffHScroll        int
	gitCommitDiffCache          map[string]string
	gitCommitDiffGen            int
	gitCommitMsgExpanded        bool
	gitDiffSearchOn             bool
	gitDiffSearchInput          string
	gitDiffSearchQuery          string
	gitDiffSearchIdx            int
	gitGraphLayout              graphLayout
	gitGraphCursor              int
	gitGraphScroll              int
	gitGraphDetailHash          string
	gitGraphDetailMsg           string
	gitGraphDetailFiles         []collectors.GitCommitFileStat
	gitGraphDetailGen           int
	gitGraphFocus               gitGraphFocus
	gitGraphDetailScroll        int
	gitGraphDetailHScroll       int
	gitGraphFilesScroll         int
	gitGraphFilesHScroll        int
	gitGraphBranchRef           string
	gitGraphBranchPicker        bool
	gitGraphBranchOpts          []string
	gitGraphBranchCursor        int
	gitGraphBranchScroll        int
	gitGraphBranchFilter        string
	containerSubview            containerSubview
	containerScroll             int
	containerTableWidth         int
	containerStatusMsg          string
	composeRunning              bool      // um docker compose está em andamento
	composeVerb                 string    // build / up / down / restart
	composeStart                time.Time // início, para a barra de progresso
	containerActions            map[string]string
	containerShellExitErr       string
	containerFilterOn           bool
	containerFilterInput        string
	containerFilter             string
	containerShowAll            bool // A = todos os projetos / só o atual
	containerOnlyDocker         bool // v = só containers reais (running/exited/created), esconde missing
	containerPreviewID          string
	containerPreviewLogs        string
	containerPreviewStats       string
	containerPreviewVolumes     []string
	containerCPUHistory         []float64
	containerMemHistory         []float64
	containerNetHistory         []float64
	containerStatsMode          int // 0=all 1=cpu 2=mem 3=net
	containerPreviewGen         int
	containerPortCursor         int
	containerPortPreview        string
	containerPortPreviewPort    int
	containerPortLoading        bool
	containerPortGen            int
	containerConfirmClosePort   bool
	imageScope                  imageScope
	imageContainerRepo          string
	imageAll                    []core.Image
	imageCursor                 int
	imageScroll                 int
	imageLoading                bool
	imageGen                    int
	imageStatusMsg              string
	imageConfirmRemove          bool
	imageConfirmCursor          int
	containerDeps               []collectors.ComposeDependency
	containerDepsCursor         int
	containerDepsScroll         int
	containerDetailTab          containerDetailTab
	containerDetailID           string
	containerDetailName         string
	containerDetailProjectPath  string
	containerDetailScroll       int
	containerDetailHScroll      int
	containerDetailContent      string
	containerDetailLoading      bool
	containerDetailCache        map[containerDetailTab]string
	containerDetailFollow       bool
	containerDetailFollowPaused bool
	containerDetailFollowGen    int
	containerDetailStatsLive    bool
	containerDetailStatsGen     int
	containerDetailStats        dockerStatsSample
	containerDetailCPUHist      []float64
	containerDetailMemHist      []float64
	containerDetailNetHist      []float64
	containerDetailBlkHist      []float64
	containerDetailPIDHist      []float64
	containerDetailSearchOn     bool
	containerDetailSearchInput  string
	containerDetailSearchQuery  string
	containerDetailSearchIdx    int
	apiMethod                   string
	apiURL                      string
	apiHeaders                  string
	apiAuthType                 apiAuthType
	apiAuthToken                string
	apiAuthUser                 string
	apiAuthPass                 string
	apiAuthEditPass             bool
	apiBody                     string
	apiSection                  apiSection
	apiFocus                    apiFocus
	apiParams                   []apiKV
	apiRowCursor                int
	apiRowField                 int // 0 = chave, 1 = valor
	apiRowScroll                int
	apiRespView                 apiRespView
	apiEditing                  bool
	apiOpen                     bool // true = fullscreen API client; false = tab 8 landing
	apiEditorCursor             int
	apiEditorAnchor             int // selection anchor; -1 = none
	apiEditorScroll             int
	apiResponseScroll           int
	apiHScroll                  int
	apiLoading                  bool
	apiResponseStatus           string
	apiResponseCode             int
	apiResponseTime             time.Duration
	apiResponseHeaders          string
	apiResponseBody             string
	apiResponseErr              string
	apiHistory                  []apiHistoryItem
	apiHistoryIdx               int
	apiPortIndex                int
	apiSearchOn                 bool
	apiSearchInput              string
	apiSearchQuery              string
	apiSearchIdx                int
	dbOpen                      bool
	dbEditing                   bool
	dbLoading                   bool
	dbSchemaLoading             bool
	dbPane                      dbPane
	dbTargets                   []collectors.DBTarget
	dbTargetIdx                 int
	dbTables                    []string
	dbTableCursor               int
	dbTablesScroll              int
	dbSQL                       string
	dbEditorCursor              int
	dbResult                    string
	dbResultScroll              int
	dbResultHScroll             int
	dbResultRows                int
	dbErr                       string
	dbFilterOn                  bool
	dbFilter                    string
	dbFilterInput               string
	dbSchema                    collectors.DBTableInfo
	dbSchemaErr                 string
	k8sOpen                     bool
	k8sEditing                  bool
	k8sLoading                  bool
	k8sConfirmDelete            bool
	k8sFilterOn                 bool
	k8sKind                     k8sKind
	k8sSubTab                   k8sSubTab
	k8sFocus                    k8sFocus
	k8sPane                     k8sPane
	k8sNamespace                string
	k8sContext                  string
	k8sVersion                  string
	k8sFilter                   string
	k8sCursor                   int
	k8sScroll                   int
	k8sDetailScroll             int
	k8sLogsScroll               int
	k8sYAMLScroll               int
	k8sEditorCursor             int
	k8sNodeCount                int
	k8sResources                []collectors.K8sResource
	k8sManifests                []string
	k8sDetail                   string
	k8sLogs                     string
	k8sYAML                     string
	k8sEvents                   string
	k8sStatus                   string
	k8sErr                      string
	k8sInspectName              string
	swarmOpen                   bool
	swarmLoading                bool
	swarmConfirm                bool
	swarmConfirmAction          string
	swarmKind                   swarmKind
	swarmScreen                 swarmScreen
	swarmForm                   swarmFormKind
	swarmFormField              int
	swarmFormInput              string
	swarmFormName               string
	swarmFormImage              string
	swarmFormReplicas           string
	swarmFormPort               string
	swarmFormNetwork            string
	swarmFormAvail              string
	swarmFocus                  int
	swarmActionIdx              int
	swarmCursor                 int
	swarmScroll                 int
	swarmDetailScroll           int
	swarmGen                    int
	swarmNav                    []swarmNavFrame
	swarmInfo                   collectors.SwarmInfo
	swarmNodes                  []collectors.SwarmNode
	swarmServices               []collectors.SwarmService
	swarmStacks                 []collectors.SwarmStack
	swarmTasks                  []collectors.SwarmTask
	swarmNetworks               []collectors.SwarmNetwork
	swarmSecrets                []collectors.SwarmSecret
	swarmConfigs                []collectors.SwarmConfig
	swarmEvents                 []collectors.SwarmEvent
	swarmDetail                 string
	swarmLogs                   string
	swarmStatus                 string
	swarmErr                    string
	swarmCompose                string
	swarmProject                string
	jsonOpen                    bool
	jsonEditing                 bool
	jsonSearchOn                bool
	jsonPane                    jsonPane
	jsonInput                   string
	jsonOutput                  string
	jsonErr                     string
	jsonStatus                  string
	jsonEditorCursor            int
	jsonEditorAnchor            int // selection anchor; -1 = none
	jsonScrollIn                int
	jsonScrollOut               int
	jsonSearchInput             string
	jwtOpen                     bool
	jwtEditing                  bool
	jwtPane                     jwtPane
	jwtAlg                      string
	jwtSecret                   string
	jwtInput                    string
	jwtLastToken                string
	jwtOutput                   string
	jwtErr                      string
	jwtStatus                   string
	jwtEdit                     editorState
	jwtScrollIn                 int
	jwtScrollOut                int
	jwtHScrollIn                int
	jwtHScrollOut               int
	jwtHScrollSecret            int
	ngrokOpen                   bool
	ngrokLoading                bool
	ngrokWizard                 bool
	ngrokConfirmDelete          bool
	ngrokSubTab                 ngrokSubTab
	ngrokFocus                  ngrokFocus
	ngrokCursor                 int
	ngrokScroll                 int
	ngrokReqCursor              int
	ngrokReqScroll              int
	ngrokLogScroll              int
	ngrokDetailsScroll          int
	ngrokNewPort                int
	ngrokNewPortStr             string
	ngrokNewName                string
	ngrokNewProto               string
	ngrokNewDomain              string
	ngrokNewRegion              string
	ngrokNewAuto                bool
	ngrokWizardField            int // 0 name, 1 port, 2 proto
	ngrokWizardCursor           int
	ngrokStatus                 string
	ngrokErr                    string
	ngrokForeign                int  // live tunnels on agent that belong to other projects
	ngrokShowAll                bool // true = list every live tunnel on the agent
	ngrokTunnels                []ngrokutil.Tunnel
	ngrokRequests               []ngrokutil.Request
	ngrokCfg                    ngrokutil.ProjectConfig
	ngrokAgent                  ngrokutil.AgentInfo
	cfOpen                      bool
	cfLoading                   bool
	cfWizard                    bool
	cfConfirmDelete             bool
	cfSubTab                    cfSubTab
	cfFocus                     cfFocus
	cfCursor                    int
	cfScroll                    int
	cfAcctCursor                int
	cfAcctScroll                int
	cfLogScroll                 int
	cfDetailsScroll             int
	cfNewURL                    string
	cfNewName                   string
	cfNewHostname               string
	cfNewMode                   string
	cfWizardField               int // 0 name, 1 url, 2 hostname, 3 mode
	cfWizardCursor              int
	cfStatus                    string
	cfErr                       string
	cfForeign                   int  // live tunnels not in this project config
	cfShowAll                   bool // true = list every live cloudflared on the host
	cfTunnels                   []cfutil.Tunnel
	cfAccount                   []cfutil.AccountTunnel
	cfCfg                       cfutil.ProjectConfig
	cfAuth                      cfutil.AuthInfo
	jenkinsOpen                 bool
	jenkinsLoading              bool
	jenkinsEditing              bool
	jenkinsBuildDetail          bool
	jenkinsSubTab               jenkinsSubTab
	jenkinsFocus                jenkinsFocus
	jenkinsCursor               int
	jenkinsScroll               int
	jenkinsBuildCursor          int
	jenkinsBuildScroll          int
	jenkinsLogScroll            int
	jenkinsLogHScroll           int
	jenkinsSetField             int
	jenkinsSetCursor            int
	jenkinsEditURL              string
	jenkinsEditUser             string
	jenkinsEditToken            string
	jenkinsEditFolder           string
	jenkinsEditRefresh          string
	jenkinsJobFocus             string
	jenkinsBuildFocus           int
	jenkinsStatus               string
	jenkinsErr                  string
	jenkinsConsole              string
	jenkinsQueue                int
	jenkinsGen                  int
	jenkinsJobs                 []jenkinsutil.Job
	jenkinsBuilds               []jenkinsutil.Build
	jenkinsCfg                  jenkinsutil.ProjectConfig
	jenkinsInfo                 jenkinsutil.ServerInfo
	nginxOpen                   bool
	wtList                      []collectors.GitWorktree
	wtLoading                   bool
	wtErr                       string
	wtStatus                    string
	wtCursor                    int
	wtScroll                    int
	wtFollow                    string
	diskPath                    string
	diskTargets                 []collectors.CleanTarget
	diskLoading                 bool
	diskStatus                  string
	cfd                         cloudflareState
	relPath                     string
	relState                    collectors.ReleaseState
	relRuns                     map[string]collectors.GHARun
	relLoading                  bool
	relBump                     int // 0 patch · 1 minor · 2 major
	relBumpSet                  bool
	relStatus                   string
	relWatch                    string // tag cujo workflow está sendo acompanhado
	relSkipSetup                bool   // recusou criar workflow/CHANGELOG: o próximo enter lança sem eles
	taskList                    []collectors.ProjectTask
	taskLoading                 bool
	taskPath                    string
	taskCursor                  int
	taskScroll                  int
	taskLast                    map[string]taskResult
	nginxLoading                bool
	nginxView                   nginxView
	nginxCursor                 int
	nginxScroll                 int
	nginxFileScroll             int
	nginxFileHScroll            int
	nginxStatus                 string
	nginxErr                    string
	nginxConfirmDelete          bool
	nginxWizard                 bool
	nginxWizardField            int
	nginxWizardCursor           int
	nginxNewName                string
	nginxNewServerName          string
	nginxNewTarget              string
	nginxNewRoot                string
	nginxNewPortStr             string
	nginxNewSSL                 bool
	nginxNewKind                string
	nginxNewHubDirName          string
	nginxNewPath                string
	nginxNewLabel               string
	nginxNewDist                string
	nginxWizardForHub           bool
	nginxPub                    *nginxPublish
	nginxShowAll                bool
	nginxForeign                int
	nginxLayout                 nginxutil.Layout
	nginxSites                  []nginxutil.Site
	nginxHub                    *nginxutil.Site
	nginxIncs                   []nginxutil.Site
	nginxHubProjectPath         string
	nginxTopCursor              int
	nginxTopScroll              int
	ghaOpen                     bool
	ghaLoading                  bool
	ghaConfirm                  bool
	ghaConfirmAction            string
	ghaKind                     ghaKind
	ghaScreen                   ghaScreen
	ghaForm                     ghaFormKind
	ghaFormField                int
	ghaFormName                 string
	ghaFormDesc                 string
	ghaFormTemplate             string
	ghaFormInput                string
	ghaFocus                    int
	ghaActionIdx                int
	ghaCursor                   int
	ghaScroll                   int
	ghaDetailScroll             int
	ghaGen                      int
	ghaPath                     string
	ghaRemote                   string
	ghaInfo                     collectors.GHAInfo
	ghaBilling                  collectors.GHAActionsBilling
	ghaProcesses                []collectors.GHAProcess
	ghaWorkflows                []collectors.GHAWorkflow
	ghaRuns                     []collectors.GHARun
	ghaDetail                   string
	ghaStatus                   string
	ghaErr                      string
	ghaSetupShown               bool
	ghaProcTab                  ghaProcTab
	ghaProcName                 string
	ghaProcFile                 string
	ghaProcRunID                string
	ghaProcJobs                 string
	ghaProcLogs                 string
	ghaProcYAML                 string
	ghaProcScroll               int
	ghaProcRunCursor            int
	ghaTriggerBranches          []string
	ghaTriggerCursor            int
	ghaTriggerScroll            int
	ghaTriggerWF                string
	ghaTriggerProc              string
	ghaTriggerReturn            ghaScreen
	ghaRunScope                 ghaRunScope
	ghaRunProcFilter            string          // "" = todos os processos
	ghaRunMarked                map[string]bool // bulk stop selection
	ghaNotes                    map[string]string
	ghaTriggerInputs            []collectors.GHAWorkflowInput
	ghaTriggerInputVals         []string
	ghaTriggerInputIdx          int // -1 = focus branches
	ghaTriggerAhead             int
	ghaTriggerForce             bool // confirm disparo com commits ahead
	ghaNoteEditing              bool
	ghaNoteInput                string
	ghaTriggered                map[string]time.Time
	fuzzyOn                     bool
	fuzzyInput                  string
	fuzzyCursor                 int
	deployConfirm               bool
	containerConfirmRemove      bool
	projectLogs                 string
	projectLogsLoading          bool
	projectLogsFollow           bool
	projectLogsPaused           bool
	projectLogContainerID       string
	projectLogSource            string
	statusMsg                   string
	projectGitLoading           bool
	projectDockerLoading        bool
	projectLoadGen              int
	projectContentScroll        int
	projectContentTab           Tab
	width                       int
	height                      int
	now                         time.Time
	animFrame                   int
	animOn                      bool
	quitting                    bool

	// Landing probes — filled async; View must never call CLI/network.
	landingNgrokOK      bool
	landingNgrokAvail   bool
	landingNgrokAgent   ngrokutil.AgentInfo
	landingNgrokVer     string
	landingGHANames     []string
	landingK8sNames     []string
	landingNginxNames   []string
	landingNginxPub     nginxPubInfo
	landingGHAOK        bool
	landingGHA          collectors.GHAInfo
	landingGHAProcs     int
	landingCFOK         bool
	landingCF           cfutil.AuthInfo
	landingSwarmOK      bool
	landingSwarmAvail   bool
	landingSwarm        collectors.SwarmInfo
	landingSwarmCompose string
	landingK8sOK        bool
	landingK8sAvail     bool
	landingK8sCtx       string
	landingK8sManifests int
	landingJenkinsOK    bool
	landingJenkins      jenkinsutil.ProjectConfig
	landingNginxOK      bool
	landingNginxFound   bool
	landingNginxDir     string
	landingNginxCount   int
}

func NewApp(store *core.StateStore, cfg *config.Config) *App {
	InitTheme(cfg.UI.Theme)
	a := &App{
		store:    store,
		cfg:      cfg,
		snapshot: store.Get(),
		view:     ViewDashboard,
		tab:      TabGit,
		now:      time.Now(),
		// Túneis órfãos (cloudflared filho que sobrevive a um restart do
		// devscope) ficavam escondidos até apertar "A" — por padrão já mostra
		// todos, e "A" agora serve pra filtrar só o projeto se quiser.
		cfShowAll: true,
	}
	a.openProjectFromCwd()
	return a
}

func (a *App) Init() tea.Cmd {
	cmds := []tea.Cmd{
		tea.Tick(300*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg{} }),
		// A conta decide em quais projetos o módulo Cloudflare aparece.
		fetchCloudflareAccount(),
	}
	if cmd := a.kickAnim(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if a.selectedProject != nil {
		cmds = append(cmds,
			a.startProjectLoad(a.selectedProject.Path),
			// `devscope` dentro de um projeto entra direto no módulo, sem
			// passar pelo openProject — e sem esta sondagem a sidebar abria
			// com os quinze módulos, em todo projeto, para sempre.
			a.probeModuleCaps(a.selectedProject))
	}
	return tea.Batch(cmds...)
}

// syncedApp envolve o App e força uma repintura completa só no resize.
// bubbletea v1.2.4 tinha bugs conhecidos no renderer incremental (skip de
// linha inconsistente entre terminais — ver charmbracelet/bubbletea#1232,
// #1251) que causavam paineis empilhados/duplicados; isso foi corrigido
// via upgrade de dependência (v1.2.4 -> v1.3.10). A única repintura forçada
// que ainda vale a pena manter é no WindowSizeMsg: o cálculo de quantas
// linhas "sobraram" do quadro anterior pode ficar errado bem no frame em
// que a altura/largura do terminal muda, e um ClearScreen aí é barato
// (resize já é, por si só, um evento raro e visualmente disruptivo).
type syncedApp struct {
	*App
}

func (s *syncedApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := s.App.Update(msg)
	if _, ok := msg.(tea.WindowSizeMsg); ok {
		return s, tea.Batch(cmd, tea.ClearScreen)
	}
	return s, cmd
}

func (a *App) Run() error {
	defer RestoreTerminalTheme()
	p := tea.NewProgram(&syncedApp{App: a}, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		a.handleGitMouseClick(msg)
		return a, nil
	case tea.KeyMsg:
		if a.themeOn {
			return a.updateThemePicker(msg)
		}
		if a.aiPickerOn {
			return a.updateAIPicker(msg)
		}
		if a.userCfgOn {
			return a.updateUserConfig(msg)
		}
		if a.helpOn {
			return a.updateHelp(msg)
		}
		if a.containerSubview == containerSubviewShellReturn {
			switch msg.String() {
			case "enter", "esc":
				cmd := a.dismissContainerShellReturn()
				return a, cmd
			case "q", "ctrl+c":
				a.quitting = true
				return a, tea.Quit
			}
			return a, nil
		}
		if a.gitComposeOn {
			return a.updateGitCompose(msg)
		}
		if a.dockerAddOn {
			return a.updateDockerAdd(msg)
		}
		if a.gitPromptOn {
			return a.updateGitPrompt(msg)
		}
		if a.gitConfirmOn {
			return a.updateGitConfirm(msg)
		}
		if a.gitConflictOn {
			if a.gitSubview == gitSubviewFileDiff {
				return a.updateGitConflictDiff(msg)
			}
			return a.updateGitConflict(msg)
		}
		if a.gitBranchFilterOn {
			return a.updateGitBranchFilter(msg)
		}
		if a.dbFilterOn {
			return a.updateDbFilter(msg, a.currentProject())
		}
		if a.gitDiffSearchOn {
			return a.updateGitDiffSearch(msg)
		}
		if a.containerFilterOn {
			return a.updateContainerFilter(msg)
		}
		if a.containerDetailSearchOn {
			return a.updateContainerDetailSearch(msg)
		}
		if a.apiSearchOn {
			return a.updateApiSearch(msg)
		}
		if a.fuzzyOn {
			return a.updateFuzzy(msg)
		}
		if a.filterOn {
			return a.updateFilter(msg)
		}
		if a.deployConfirm {
			return a.updateDeployConfirm(msg)
		}
		if a.containerConfirmRemove {
			return a.updateContainerRemoveConfirm(msg)
		}
		if a.containerConfirmClosePort {
			return a.updateContainerClosePortConfirm(msg)
		}
		return a.updateKey(msg)

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case animTickMsg:
		if a.view == ViewRelax {
			// O engine converte tempo real em passos fixos de simulação: um
			// tick atrasado dá os passos que faltaram, um adiantado só desenha.
			a.relaxEng.advance(time.Now(), func() {
				a.animFrame++
				a.stepRelax()
			})
			a.applyRelaxPending()
			return a, scheduleRelaxTick()
		}
		a.animFrame++
		if a.needsAnim() {
			return a, scheduleAnimTick()
		}
		a.animOn = false
		return a, nil

	case toolLandingMsg:
		a.handleToolLandingMsg(msg)
		return a, nil

	case moduleCapsMsg:
		a.handleModuleCapsMsg(msg)
		return a, nil

	case tickMsg:
		a.snapshot = a.store.Get()
		// Projeto apagado encolhe a lista: o cursor não pode ficar apontando pro nada.
		if n := len(a.filteredProjects()); n > 0 && a.cursor >= n {
			a.cursor = n - 1
		}
		a.now = time.Now()
		a.sampleHostMetrics()
		var cmds []tea.Cmd
		cmds = append(cmds, tea.Tick(300*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg{} }))
		if cmd := a.kickAnim(); cmd != nil {
			cmds = append(cmds, cmd)
		}
		if a.view == ViewProject {
			if p := a.currentProject(); p != nil {
				if a.projectGitLoading && p.Git != nil {
					a.projectGitLoading = false
					if p.Git.IsRepo {
						a.initGitTab(p)
					}
				}
				if a.tab == TabGit && p.Git != nil && p.Git.IsRepo {
					a.syncGitBranchesFrom(p)
					if cmd := a.maybeRefreshGitWorkingTree(); cmd != nil {
						cmds = append(cmds, cmd)
					}
				}
				if a.tab == TabContainers && a.containerSubview == containerSubviewList && a.containerPreviewID != "" {
					a.restoreContainerCursor(a.containerPreviewID)
				}
			}
		}
		return a, tea.Batch(cmds...)

	case wtLoadedMsg:
		a.handleWorktreesLoaded(msg)
		return a, nil

	case wtActionMsg:
		return a, a.handleWorktreeAction(msg)

	case tasksLoadedMsg:
		a.handleTasksLoaded(msg)
		return a, nil

	case taskDoneMsg:
		a.handleTaskDone(msg)
		return a, nil

	case gitWTRefreshedMsg:
		a.handleGitWTRefreshed(msg)
		return a, nil

	case gitCommitsLoadedMsg:
		a.handleGitCommitsLoaded(msg)
		return a, nil

	case gitCommitDetailLoadedMsg:
		return a, a.handleGitCommitDetailLoaded(msg)

	case gitCommitDiffLoadedMsg:
		a.handleGitCommitDiffLoaded(msg)
		return a, nil

	case gitWTDiffMsg:
		if msg.file == a.gitWTDiffFile || a.gitWTDiffFile == "" {
			a.gitWTDiff = msg.diff
			a.gitWTDiffFile = msg.file
			a.gitWTDiffScroll = 0
		}
		return a, nil

	case gitActionDoneMsg:
		a.handleGitActionDone(msg)
		a.pushGitActivity(msg)
		a.appendGitCommandLog(msg)
		if msg.err == nil && needsGitBranchCommitsReload(msg.action) {
			branch := a.gitViewBranch
			if msg.action == "rename-branch" && msg.newBranch != "" {
				branch = msg.newBranch
			}
			if branch == "" {
				if p := a.currentProject(); p != nil && p.Git != nil {
					branch = p.Git.Branch
				}
			}
			if branch != "" {
				return a, a.requestGitBranchCommits(msg.path, branch)
			}
		}
		return a, nil

	case containerDetailLoadedMsg:
		cmd := a.handleContainerDetailLoaded(msg)
		return a, cmd

	case containerDetailFollowMsg:
		return a, a.handleContainerDetailFollow(msg)

	case containerDetailStatsMsg:
		return a, a.handleContainerDetailStats(msg)

	case apiResponseMsg:
		a.handleApiResponse(msg)
		return a, nil

	case dbTablesMsg, dbQueryMsg, dbSchemaMsg:
		return a.handleDbMsg(msg)

	case k8sLoadedMsg, k8sActionMsg, k8sDetailMsg, k8sNsMsg, k8sEditReadyMsg, k8sInspectMsg, k8sMetaMsg:
		return a.handleK8sMsg(msg)

	case swarmLoadedMsg, swarmActionMsg, swarmDetailMsg, swarmTickMsg:
		return a.handleSwarmMsg(msg)

	case ngrokLoadedMsg, ngrokActionMsg:
		return a.handleNgrokMsg(msg)

	case cfLoadedMsg, cfActionMsg:
		return a.handleCFMsg(msg)

	case jenkinsLoadedMsg, jenkinsActionMsg, jenkinsTickMsg:
		return a.handleJenkinsMsg(msg)

	case nginxPubLoadedMsg, nginxPubStepMsg, nginxPubDoneMsg:
		return a, a.handleNginxPublishMsg(msg)

	case nginxLoadedMsg, nginxActionMsg, nginxIncsLoadedMsg:
		return a.handleNginxMsg(msg)

	case ghaLoadedMsg, ghaActionMsg, ghaDetailMsg, ghaTickMsg, ghaAuthDoneMsg:
		return a.handleGHAMsg(msg)

	case projectLogFollowMsg:
		if a.projectLogContainerID == msg.id && a.projectLogsFollow && !a.projectLogsPaused {
			if msg.logs != "" {
				a.projectLogs += msg.logs
			}
		}
		if a.projectLogsFollow && a.projectLogContainerID != "" && !a.projectLogsPaused {
			return a, tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
				logs, _ := collectors.DockerLogsSince(a.projectLogContainerID, 2, 80)
				return projectLogFollowMsg{id: a.projectLogContainerID, logs: logs}
			})
		}
		return a, nil

	case deployDoneMsg:
		if msg.err != nil {
			a.statusMsg = "deploy: " + msg.err.Error()
		} else {
			a.statusMsg = "deploy concluído ✓"
		}
		a.deployConfirm = false
		a.snapshot = a.store.Get()
		return a, nil

	case containerActionDoneMsg:
		a.handleContainerActionDone(msg)
		return a, a.requestContainerPreview()

	case containerShellDoneMsg:
		cmd := a.handleContainerShellDone(msg)
		return a, cmd

	case containerPreviewMsg:
		a.handleContainerPreview(msg)
		return a, nil

	case containerPortPreviewMsg:
		a.handleContainerPortPreview(msg)
		return a, nil

	case gitGraphDetailMsg:
		a.handleGitGraphDetail(msg)
		return a, nil

	case dockerImagesLoadedMsg:
		a.handleDockerImagesLoaded(msg)
		return a, nil

	case dockerImagesRemovedMsg:
		return a, a.handleDockerImagesRemoved(msg)

	case dockerRefreshedMsg:
		a.snapshot = a.store.Get()
		a.restoreContainerCursor(a.containerPreviewID)
		return a, a.requestContainerPreview()

	case projectGitLoadedMsg:
		cmd := a.handleProjectGitLoaded(msg)
		return a, cmd

	case projectDockerLoadedMsg:
		a.handleProjectDockerLoaded(msg)
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			return a, a.requestContainerPreview()
		}
		return a, nil

	case composeDoneMsg:
		a.handleComposeDone(msg)
		return a, nil

	case dockerHubSearchDoneMsg:
		return a, a.handleDockerHubSearchDone(msg)

	case dockerHubDetailsDoneMsg:
		a.handleDockerHubDetailsDone(msg)
		return a, nil

	case dockerHubTagsDoneMsg:
		a.handleDockerHubTagsDone(msg)
		return a, nil

	case dockerAddComposeReadyMsg:
		a.handleDockerAddComposeReady(msg)
		return a, nil

	case dockerAddSavedMsg:
		return a, a.handleDockerAddSaved(msg)

	case projectLogsLoadedMsg:
		a.handleProjectLogsLoaded(msg)
		return a, nil

	case relLoadedMsg:
		a.handleReleaseLoaded(msg)
		return a, nil

	case cfdAccountMsg:
		return a, a.handleCloudflareAccount(msg)

	case cfdAccountTickMsg:
		return a, a.handleCloudflareTick()

	case cfdListMsg:
		a.handleCloudflareList(msg)
		return a, nil

	case cfdDetailMsg:
		a.handleCloudflareDetail(msg)
		return a, nil

	case cfdLinkedMsg:
		return a, a.handleCloudflareLinked(msg)

	case relTaggedMsg:
		return a, a.handleReleaseTagged(msg)

	case relSetupMsg:
		return a, a.handleReleaseSetup(msg)

	case relPollMsg:
		return a, a.handleReleasePoll(msg)

	case relRunsMsg:
		return a, a.handleReleaseRuns(msg)

	case diskLoadedMsg:
		a.handleDiskLoaded(msg)
		return a, nil

	case diskCleanedMsg:
		return a, a.handleDiskCleaned(msg)

	case portsLoadedMsg:
		a.handlePortsLoaded(msg)
		return a, nil

	case portStoppedMsg:
		return a, a.handlePortStopped(msg)

	case projectShellDoneMsg:
		a.handleProjectShellDone(msg)
		return a, nil

	case appLaunchedMsg:
		a.handleAppLaunched(msg)
		return a, nil

	case containerShellFallbackMsg:
		return a, a.containerExecShellFallback(msg)

	case tea.QuitMsg:
		a.quitting = true
		return a, tea.Quit
	}
	return a, nil
}

func (a *App) updateGitBranchFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.gitBranchFilterOn = false
		a.gitBranchFilterInput = ""
		a.gitBranchFilter = ""
		if p := a.currentProject(); p != nil && p.Git != nil {
			a.syncGitBranchCursor(p.Git.Branches)
		}
	case "enter":
		a.gitBranchFilterOn = false
		a.gitBranchFilter = strings.TrimSpace(a.gitBranchFilterInput)
		a.gitBranchFilterInput = ""
		if p := a.currentProject(); p != nil && p.Git != nil {
			a.syncGitBranchCursor(p.Git.Branches)
		}
	case "backspace":
		if len(a.gitBranchFilterInput) > 0 {
			r := []rune(a.gitBranchFilterInput)
			a.gitBranchFilterInput = string(r[:len(r)-1])
		}
		a.gitBranchFilter = strings.TrimSpace(a.gitBranchFilterInput)
		if p := a.currentProject(); p != nil && p.Git != nil {
			a.syncGitBranchCursor(p.Git.Branches)
		}
	default:
		if len(msg.String()) == 1 {
			a.gitBranchFilterInput += msg.String()
			a.gitBranchFilter = strings.TrimSpace(a.gitBranchFilterInput)
			if p := a.currentProject(); p != nil && p.Git != nil {
				a.syncGitBranchCursor(p.Git.Branches)
			}
		}
	}
	return a, nil
}

func (a *App) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		a.filterOn = false
		a.filterInput = ""
		a.filter = ""
		a.resetHomeCursor()
	case "enter":
		a.filterOn = false
		a.filter = strings.TrimSpace(a.filterInput)
		a.filterInput = ""
	case "backspace":
		if len(a.filterInput) > 0 {
			r := []rune(a.filterInput)
			a.filterInput = string(r[:len(r)-1])
		}
		a.filter = strings.TrimSpace(a.filterInput)
		a.resetHomeCursor()
	default:
		if len(msg.String()) == 1 {
			a.filterInput += msg.String()
			a.filter = strings.TrimSpace(a.filterInput)
			a.resetHomeCursor()
		}
	}
	return a, nil
}

func (a *App) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// API/DB field editing must receive every key (incl. q/k/?//) — like a normal text editor.
	if a.view == ViewProject && a.tab == TabAPI && a.apiOpen && a.apiEditing {
		return a.updateProject(msg)
	}
	if a.view == ViewProject && a.tab == TabDatabase && a.dbOpen && (a.dbEditing || a.dbFilterOn) {
		return a.updateProject(msg)
	}
	if a.view == ViewProject && a.tab == TabKubernetes && a.k8sOpen && a.k8sEditing {
		return a.updateProject(msg)
	}
	if a.view == ViewProject && a.tab == TabJSON && a.jsonOpen && (a.jsonEditing || a.jsonSearchOn) {
		return a.updateProject(msg)
	}
	if a.view == ViewProject && a.tab == TabJWT && a.jwtOpen && a.jwtEditing {
		return a.updateProject(msg)
	}
	if a.view == ViewProject && a.tab == TabNginx && (a.nginxWizard || (a.nginxPub != nil && a.nginxPub.editing)) {
		return a.updateProject(msg)
	}

	switch {
	case key.Matches(msg, key.NewBinding(key.WithKeys("q", "ctrl+c"))):
		a.quitting = true
		return a, tea.Quit

	case msg.String() == "?":
		a.helpOn = true
		a.helpScroll = 0
		a.helpTab = 0
		return a, nil

	// Só no dashboard: como atalho global, T maiúsculo era engolido em todo
	// campo de texto que não estivesse na lista de exceções acima (wizards de
	// túnel, formulários do GH Actions, mensagem de commit…).
	case msg.String() == "T" && a.view == ViewDashboard:
		a.openThemePicker()
		return a, nil

	case msg.String() == "ctrl+t":
		if a.view == ViewRelax {
			a.closeRelax()
			return a, nil
		}
		a.openRelax()
		return a, a.kickAnim()

	case msg.String() == "ctrl+p":
		if a.view == ViewDashboard {
			a.openJump()
			return a, nil
		}
	}

	switch a.view {
	case ViewDashboard:
		return a.updateDashboard(msg)
	case ViewProject:
		return a.updateProject(msg)
	case ViewRelax:
		return a.updateRelax(msg)
	}
	return a, nil
}

func (a *App) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	viewport := a.helpViewport()
	switch key := msg.String(); key {
	case "esc", "?", "q":
		a.helpOn = false
		a.helpScroll = 0
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		if i := int(key[0] - '1'); i < helpGroupCount() {
			a.helpTab = i
			a.helpScroll = 0
		}
	case "left", "h", "shift+tab":
		a.helpShiftGroup(-1)
	case "right", "l", "tab":
		a.helpShiftGroup(1)
	case "up", "k":
		a.helpScroll = maxInt(0, a.helpScroll-1)
	case "down", "j":
		a.helpScroll++
	case "pgup":
		a.helpScroll = maxInt(0, a.helpScroll-viewport)
	case "pgdown":
		a.helpScroll += viewport
	case "home", "g":
		a.helpScroll = 0
	}
	return a, nil
}

// helpShiftGroup circula entre os grupos: são poucos, e dar a volta evita a
// sensação de que a seta travou na ponta.
func (a *App) helpShiftGroup(delta int) {
	n := helpGroupCount()
	a.helpTab = (a.helpTab + delta + n) % n
	a.helpScroll = 0
}

func (a *App) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if a.dashboardSubview == dashboardSubviewShellReturn {
		switch msg.String() {
		case "enter", "esc":
			a.dismissProjectShellReturn()
		case "q", "ctrl+c":
			a.quitting = true
			return a, tea.Quit
		}
		return a, nil
	}

	if a.dashboardSubview == dashboardSubviewPorts {
		return a.handlePortsKeys(msg)
	}

	projects := a.homeProjects()

	switch msg.String() {
	case "/":
		a.openJump()
	case "f":
		a.filterOn = true
		a.filterInput = a.filter
		return a, nil
	case "esc":
		if a.filter != "" || a.pendingOnly {
			a.filter = ""
			a.filterInput = ""
			a.pendingOnly = false
			a.resetHomeCursor()
		}
		return a, nil
	case "up", "k":
		a.moveHome("up", projects)
	case "down", "j":
		a.moveHome("down", projects)
	case "left", "right":
		a.moveHome(msg.String(), projects)
	case "enter":
		if len(projects) > 0 && a.cursor < len(projects) {
			return a, a.openHub(projects[a.cursor])
		}
	case "E", "shift+e":
		if len(projects) > 0 && a.cursor < len(projects) {
			return a, a.projectExecShell(projects[a.cursor].Path)
		}
	case "O", "shift+o", "ctrl+o":
		if len(projects) > 0 && a.cursor < len(projects) {
			return a, a.openProjectAI(projects[a.cursor].Path)
		}
	case "C", "shift+c":
		a.openUserConfig()
	case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
		dir := ""
		if len(projects) > 0 && a.cursor < len(projects) {
			dir = projects[a.cursor].Path
		}
		return a, a.runAppShortcut(msg.String(), dir)
	case "g":
		if len(projects) > 0 && a.cursor < len(projects) {
			return a, a.openProject(projects[a.cursor], TabGit)
		}
	case "c":
		if len(projects) > 0 && a.cursor < len(projects) {
			return a, a.openProject(projects[a.cursor], TabContainers)
		}
	case "p":
		a.pendingOnly = !a.pendingOnly
		a.resetHomeCursor()
	case "P", "shift+p":
		return a, a.openPortsView()
	case "r":
		a.snapshot = a.store.Get()
	}
	return a, nil
}

func (a *App) closeToolClients() {
	a.apiOpen = false
	a.dbOpen = false
	a.k8sOpen = false
	a.swarmOpen = false
	a.swarmConfirm = false
	a.swarmGen++
	a.jsonOpen = false
	a.jwtOpen = false
	a.ngrokOpen = false
	a.ngrokWizard = false
	a.ngrokConfirmDelete = false
	a.cfOpen = false
	a.cfWizard = false
	a.cfConfirmDelete = false
	a.jenkinsOpen = false
	a.jenkinsEditing = false
	a.jenkinsBuildDetail = false
	a.jenkinsGen++
	a.ghaOpen = false
	a.ghaConfirm = false
	a.ghaGen++
}

func tabIndex(t Tab) int {
	for i, x := range AllTabs {
		if x == t {
			return i
		}
	}
	return 0
}

// cycleProjectTab anda pelos módulos VISÍVEIS. Ciclar por módulo que não está
// na sidebar faria a seleção sumir da tela — `t` é quem traz o resto.
func (a *App) cycleProjectTab(delta int, p *core.Project) tea.Cmd {
	a.closeToolClients()
	tabs := a.visibleTabs()
	n := len(tabs)
	i := 0
	for idx, t := range tabs {
		if t == a.tab {
			i = idx
			break
		}
	}
	i = (i + delta%n + n) % n
	return a.switchProjectTab(tabs[i], p)
}

func (a *App) switchProjectTab(t Tab, p *core.Project) tea.Cmd {
	a.tab = t
	a.tabCursor = 0
	a.projectContentScroll = 0
	var cmds []tea.Cmd
	switch t {
	case TabOverview:
		a.overviewDetail = false
	case TabGit:
		if p != nil {
			a.initGitTab(p)
		}
	case TabWorktrees:
		a.wtStatus = ""
		cmds = append(cmds, a.loadWorktrees(p))
	case TabTasks:
		cmds = append(cmds, a.loadTasks(p))
	case TabCloudflare:
		cmds = append(cmds, a.loadCloudflare(p))
	case TabReleases:
		cmds = append(cmds, a.loadRelease(p))
		if a.relWatch != "" {
			cmds = append(cmds, relPoll(a.relPath))
		}
	case TabContainers:
		a.initContainersTab()
		cmds = append(cmds, a.requestContainerPreview())
	case TabKubernetes:
		a.enterK8sTab(p)
		if !a.landingK8sOK {
			cmds = append(cmds, a.probeToolLanding(TabKubernetes, p))
		}
	case TabSwarm:
		a.enterSwarmTab(p)
		if !a.landingSwarmOK {
			cmds = append(cmds, a.probeToolLanding(TabSwarm, p))
		}
	case TabLogs:
		if p != nil {
			cmds = append(cmds, a.initLogsTab(p))
		}
	case TabAPI:
		a.enterApiTab(p)
	case TabDatabase:
		a.enterDbTab(p)
	case TabJSON:
		a.enterJsonTab(p)
	case TabJWT:
		a.enterJwtTab(p)
	case TabNgrok:
		a.enterNgrokTab(p)
		if !a.landingNgrokOK {
			cmds = append(cmds, a.probeToolLanding(TabNgrok, p))
		}
	case TabCFTunnel:
		a.enterCFTab(p)
		if !a.landingCFOK {
			cmds = append(cmds, a.probeToolLanding(TabCFTunnel, p))
		}
	case TabJenkins:
		a.enterJenkinsTab(p)
		if !a.landingJenkinsOK {
			cmds = append(cmds, a.probeToolLanding(TabJenkins, p))
		}
	case TabNginx:
		a.enterNginxTab(p)
		if !a.landingNginxOK {
			cmds = append(cmds, a.probeToolLanding(TabNginx, p))
		}
	case TabActions:
		a.enterGHATab(p)
		if !a.landingGHAOK {
			cmds = append(cmds, a.probeToolLanding(TabActions, p))
		}
	}
	return tea.Batch(cmds...)
}

func (a *App) openProject(p core.Project, tab Tab) tea.Cmd {
	a.snapshot = a.store.Get()
	cp := p
	for _, sp := range a.snapshot.Projects {
		if pathsMatch(sp.Path, p.Path) {
			cp = sp
			break
		}
	}
	a.selectedProject = &cp
	a.view = ViewProject
	a.tab = tab
	a.projectContentTab = tab
	a.projectContentScroll = 0
	a.tabCursor = 0
	if tab == TabGit {
		a.initGitTab(&cp)
	}
	if tab == TabContainers {
		a.initContainersTab()
	}
	if tab == TabAPI {
		a.apiOpen = false
	}
	if tab == TabDatabase {
		a.dbOpen = false
	}
	if tab == TabKubernetes {
		a.k8sOpen = false
	}
	if tab == TabSwarm {
		a.swarmOpen = false
	}
	if tab == TabActions {
		a.ghaOpen = false
	}
	if tab == TabJSON {
		a.jsonOpen = false
	}
	if tab == TabJWT {
		a.jwtOpen = false
	}
	if tab == TabNgrok {
		a.ngrokOpen = false
	}
	if tab == TabCFTunnel {
		a.cfOpen = false
	}
	if tab == TabJenkins {
		a.jenkinsOpen = false
	}
	if tab == TabNginx {
		a.nginxOpen = false
	}
	// Projeto novo: a sondagem anterior não vale mais, e até a nova voltar a
	// sidebar mostra tudo (moduleCaps.relevant devolve true enquanto !ready).
	a.moduleCaps = moduleCaps{}
	a.showAllModules = false

	var cmds []tea.Cmd
	cmds = append(cmds, a.startProjectLoad(cp.Path), a.probeModuleCaps(&cp))
	if tab == TabLogs {
		cmds = append(cmds, a.initLogsTab(&cp))
	}
	if tab == TabOverview {
		a.overviewDetail = false
	}
	if tab == TabContainers {
		cmds = append(cmds, a.requestContainerPreview())
	}
	return tea.Batch(cmds...)
}

func (a *App) updateProject(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "?" {
		a.helpOn = true
		a.helpScroll = 0
		a.helpTab = 0
		return a, nil
	}

	if a.containerSubview == containerSubviewShellReturn {
		switch msg.String() {
		case "enter", "esc":
			cmd := a.dismissContainerShellReturn()
			return a, cmd
		}
		return a, nil
	}

	p := a.currentProject()
	if p == nil {
		return a, nil
	}

	if a.tab == TabContainers && a.containerSubview == containerSubviewDetail {
		return a.handleContainerDetailKeys(msg, p)
	}
	if a.tab == TabContainers && a.containerSubview == containerSubviewPorts {
		return a.handleContainerPortsKeys(msg, p)
	}
	if a.tab == TabContainers && a.containerSubview == containerSubviewImages {
		return a.handleContainerImagesKeys(msg, p)
	}
	if a.tab == TabContainers && a.containerSubview == containerSubviewDeps {
		return a.handleContainerDepsKeys(msg, p)
	}
	if a.tab == TabGit && a.gitSubview == gitSubviewGraph {
		return a.handleGitGraphKeys(msg, p)
	}
	if a.tab == TabGit && (a.gitSubview == gitSubviewBranch || a.gitSubview == gitSubviewCommit || a.gitSubview == gitSubviewFileDiff) {
		return a.handleGitDedicatedKeys(msg, p)
	}
	if a.tab == TabAPI && a.apiOpen {
		return a.handleApiKeys(msg, p)
	}
	if a.tab == TabDatabase && a.dbOpen {
		return a.handleDbKeys(msg, p)
	}
	if a.tab == TabKubernetes && a.k8sOpen {
		return a.handleK8sKeys(msg, p)
	}
	if a.tab == TabSwarm && a.swarmOpen {
		return a.handleSwarmKeys(msg, p)
	}
	if a.tab == TabActions && a.ghaOpen {
		return a.handleGHAKeys(msg, p)
	}
	if a.tab == TabJSON && a.jsonOpen {
		return a.handleJsonKeys(msg, p)
	}
	if a.tab == TabJWT && a.jwtOpen {
		return a.handleJwtKeys(msg, p)
	}
	if a.tab == TabNgrok && a.ngrokOpen {
		return a.handleNgrokKeys(msg, p)
	}
	if a.tab == TabCFTunnel && a.cfOpen {
		return a.handleCFKeys(msg, p)
	}
	if a.tab == TabJenkins && a.jenkinsOpen {
		return a.handleJenkinsKeys(msg, p)
	}
	if a.tab == TabNginx && a.nginxPub != nil {
		return a.handleNginxPublishKeys(msg, p)
	}
	// Projeto sem nginx próprio: a ação principal da abertura é publicar.
	publishOnly := a.landingNginxOK && !a.landingNginxFound && a.landingNginxPub.publishable
	if a.tab == TabNginx && !a.nginxOpen && (msg.String() == "p" || (msg.String() == "enter" && publishOnly)) {
		return a, a.startNginxPublish(p)
	}
	if a.tab == TabNginx && a.nginxOpen {
		return a.handleNginxKeys(msg, p)
	}
	if a.tab == TabWorktrees {
		if cmd, ok := a.handleWorktreeKeys(msg, p); ok {
			return a, cmd
		}
	}
	if a.tab == TabTasks {
		if cmd, ok := a.handleTaskKeys(msg, p); ok {
			return a, cmd
		}
	}
	if a.tab == TabReleases {
		if cmd, ok := a.handleReleaseKeys(msg, p); ok {
			return a, cmd
		}
	}
	if a.tab == TabCloudflare {
		if cmd, ok := a.handleCloudflareKeys(msg, p); ok {
			return a, cmd
		}
	}
	if a.tab == TabOverview {
		if cmd, ok := a.handleHubKeys(msg, p); ok {
			return a, cmd
		}
	}

	switch msg.String() {
	case "esc":
		if a.tab == TabContainers && a.containerSubview == containerSubviewDetail {
			a.containerSubview = containerSubviewList
			a.containerDetailCache = nil
			return a, nil
		}
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && a.gitDrawer != gitDrawerNone {
			a.closeGitDrawer()
			return a, nil
		}
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && a.gitBranchFilter != "" {
			a.gitBranchFilter = ""
			a.gitBranchFilterInput = ""
			if p.Git != nil {
				a.syncGitBranchCursor(p.Git.Branches)
			}
			return a, nil
		}
		// Um nível por vez: o módulo volta para as áreas do projeto.
		if a.tab != TabOverview {
			a.focusHub(a.tab)
			a.closeToolClients()
			return a, a.switchProjectTab(TabOverview, p)
		}
		a.view = ViewDashboard
		a.selectedProject = nil
		a.gitRenderCache = nil
		a.projectGitLoading = false
		a.projectDockerLoading = false
		a.closeToolClients()
		return a, nil
	case "tab":
		return a, a.cycleProjectTab(1, p)
	case "shift+tab":
		return a, a.cycleProjectTab(-1, p)
	case "t":
		a.showAllModules = !a.showAllModules
		if a.showAllModules {
			a.statusMsg = "todos os módulos"
		} else {
			a.statusMsg = "só os módulos deste projeto"
		}
		return a, nil
	case "pgup":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && a.gitFocus == gitFocusFiles {
			return a, a.updateGitCursor(-5, p, false)
		}
		a.projectContentScroll -= maxInt(1, a.projectPanelHeight()-4)
		if a.projectContentScroll < 0 {
			a.projectContentScroll = 0
		}
		return a, nil
	case "pgdown":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && a.gitFocus == gitFocusFiles {
			return a, a.updateGitCursor(5, p, false)
		}
		a.projectContentScroll += maxInt(1, a.projectPanelHeight()-4)
		return a, nil
	case "L":
		if a.tab == TabActions && !a.ghaOpen {
			a.ghaPath = p.Path
			if p.Git != nil {
				a.ghaRemote = p.Git.Remote
			}
			if a.ghaRemote == "" {
				a.ghaRemote = collectors.GitRemoteOrigin(p.Path)
			}
			if a.landingGHAOK {
				a.ghaInfo = a.landingGHA
			}
			return a, a.ghaBeginLogin()
		}
	case "!":
		if a.tab == TabActions && !a.ghaOpen {
			return a, a.openGHAClient(p)
		}
	case "o", "O":
		if a.gitTabReady(p) {
			if a.gitFocus == gitFocusCmdLog {
				a.openSelectedGitCmdLogURL()
				return a, nil
			}
			a.gitOpenPullRequest(p)
			return a, nil
		}
		a.openProjectURL(p)
	case "D", "shift+d", "shift+D":
		// Terminals usually report Shift+D as "D", not "shift+d".
		if a.gitTabReady(p) {
			a.gitToggleMarkedBranch(p)
			return a, nil
		}
		// Containers panel advertises S-D as compose down — prefer that there.
		if a.tab == TabContainers && (p.HasDockerCompose || collectors.ComposeFile(p.Path) != "") {
			a.noteCompose("compose down…")
			return a, a.composeDown(p.Path)
		}
		if p.DeployScript != "" {
			a.deployConfirm = true
			a.statusMsg = "confirmar deploy (" + p.DeployScript + ")? y/n"
		} else if p.HasDockerCompose || collectors.ComposeFile(p.Path) != "" {
			a.noteCompose("compose down…")
			return a, a.composeDown(p.Path)
		} else {
			a.statusMsg = "nenhum script de deploy detectado"
		}
	case "e":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.containerExecShell(c)
			}
		}
	case "E", "shift+e":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.containerExecShell(c)
			}
		}
		return a, a.projectExecShell(p.Path)
	case "shift+u", "U":
		// Terminals usually report Shift+U as "U", not "shift+u".
		if p.HasDockerCompose || collectors.ComposeFile(p.Path) != "" {
			a.noteCompose("compose up…")
			return a, a.composeUp(p.Path)
		}
		a.noteCompose("docker-compose não encontrado")
	case "shift+b", "B":
		// Terminals usually report Shift+B as "B", not "shift+b".
		// Só nos containers: sobe reconstruindo as imagens (up -d --build).
		if a.tab == TabContainers {
			if p.HasDockerCompose || collectors.ComposeFile(p.Path) != "" {
				a.noteCompose("compose up --build…")
				return a, a.composeBuild(p.Path)
			}
			a.noteCompose("docker-compose não encontrado")
		}
	case "d":
		if a.gitTabReady(p) {
			a.startGitDeleteBranch(p)
			return a, nil
		}
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				a.containerConfirmRemove = true
				a.containerStatusMsg = "modal delete  y confirma  n/esc cancela"
			}
		}
	case "f":
		if a.tab == TabLogs {
			return a, a.startProjectLogsFollow()
		}
	case "r":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.containerStartOrRestart(c)
			}
		}
		if a.tab == TabLogs {
			a.projectLogsLoading = true
			return a, a.loadProjectLogs(p)
		}
		if a.tab == TabLogs && a.projectLogsFollow {
			a.projectLogsPaused = !a.projectLogsPaused
			if !a.projectLogsPaused {
				return a, a.startProjectLogsFollow()
			}
			return a, nil
		}
	case "p":
		if a.gitTabReady(p) {
			return a, a.gitPull(p)
		}
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.containerPause(c)
			}
		}
		if a.tab == TabLogs && a.projectLogsFollow {
			a.projectLogsPaused = !a.projectLogsPaused
			if !a.projectLogsPaused {
				return a, a.startProjectLogsFollow()
			}
			return a, nil
		}
	case "i":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.openContainerImages(c)
			}
		}
	case "ctrl+o":
		// A IA abre na pasta do projeto — dentro dele o atalho vale igual à
		// tela inicial, senão é preciso sair para pedir ajuda sobre o que
		// está na frente.
		return a, a.openProjectAI(p.Path)
	case "ctrl+l":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			a.toggleGitDrawer(gitDrawerLog)
			return a, nil
		}
	case "ctrl+g":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			return a, a.openContainerDeps(p)
		}
		if a.tab == TabGit && a.gitTabReady(p) {
			return a, a.openGitGraph(p)
		}
	case "m":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.openContainerDetail(c, p.Path)
			}
			return a, nil
		}
	case "c":
		if a.gitTabReady(p) {
			a.startGitCompose(p)
			return a, nil
		}
	case "a":
		if a.gitTabReady(p) && a.gitFocus == gitFocusFiles {
			return a, a.gitAddFile(p)
		}
	case "A", "shift+a", "shift+A":
		if a.gitTabReady(p) && a.gitFocus == gitFocusFiles {
			return a, a.gitAddAll(p)
		}
		if a.containersTabReady(p) {
			a.containerShowAll = !a.containerShowAll
			a.tabCursor = 0
			a.containerScroll = 0
			if a.containerShowAll {
				a.containerStatusMsg = "todos os projetos + órfãos do docker (evita conflito de nome)"
			} else {
				a.containerStatusMsg = "filtrando containers do projeto (inclui missing do compose)"
			}
			return a, a.requestContainerPreview()
		}
	case "v":
		if a.containersTabReady(p) && a.containerSubview == containerSubviewList {
			a.containerOnlyDocker = !a.containerOnlyDocker
			a.tabCursor = 0
			a.containerScroll = 0
			if a.containerOnlyDocker {
				a.containerStatusMsg = "só docker: running · exited · created · paused (sem missing)"
			} else {
				a.containerStatusMsg = "mostrando também serviços compose ainda não criados (missing)"
			}
			return a, a.requestContainerPreview()
		}
	case "n", "N":
		if a.gitTabReady(p) {
			a.startGitNewBranch(p)
			return a, nil
		}
		if a.containersTabReady(p) {
			a.startDockerAdd(p)
			return a, nil
		}
	case "R", "shift+r", "shift+R":
		// Terminals usually report Shift+R as "R", not "shift+r".
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.containerToggleRestartAlways(c)
			}
			return a, nil
		}
		if a.gitTabReady(p) {
			a.startGitRenameBranch(p)
			return a, nil
		}
		if p.HasDockerCompose || collectors.ComposeFile(p.Path) != "" {
			return a, a.composeRestart(p.Path)
		}
	case "shift+m", "shift+M", "M":
		if a.gitTabReady(p) {
			a.startGitMerge(p)
			return a, nil
		}
	case "shift+p", "shift+P", "P":
		if a.gitTabReady(p) {
			return a, a.gitPush(p)
		}
	case "g":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			a.containerStatsMode = (a.containerStatsMode + 1) % 4
			return a, nil
		}
	case "s":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			if g := a.projectGitInfo(p); g != nil && g.StashCount > 0 {
				a.toggleGitDrawer(gitDrawerStash)
				return a, nil
			}
			a.gitStatusMsg = "nenhum stash neste repositório"
			return a, nil
		}
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.containerStop(c)
			}
		}
	case "x":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && p.Git != nil && p.Git.IsRepo && a.gitFocus == gitFocusCommits {
			a.toggleGitCommitSelection(p)
		}
	case "/":
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			a.containerFilterOn = true
			a.containerFilterInput = a.containerFilter
			return a, nil
		}
	case "b":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && p.Git != nil && p.Git.IsRepo {
			a.gitBranchFilterOn = true
			a.gitBranchFilterInput = a.gitBranchFilter
			a.gitFocus = gitFocusBranches
			return a, nil
		}
	case " ", "space":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			if g := a.projectGitInfo(p); g != nil && g.IsRepo {
				return a, a.gitSpaceAction(p)
			}
		}
	case "shift+c", "shift+C", "C":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && p.Git != nil && p.Git.IsRepo {
			a.gitCherryPickCopy(p)
		}
	case "shift+v", "shift+V", "V":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain && p.Git != nil && p.Git.IsRepo {
			return a, a.gitCherryPickPaste(p)
		}
	case "up", "k", "shift+up", "shift+k":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			shift := strings.HasPrefix(msg.String(), "shift+")
			return a, a.updateGitCursor(-1, p, shift)
		}
		if cmd := a.tabNav(-1, p); cmd != nil {
			return a, cmd
		}
		if a.tab == TabOverview || a.tab == TabLogs {
			if a.projectContentScroll > 0 {
				a.projectContentScroll--
			}
			return a, nil
		}
	case "down", "j", "shift+down", "shift+j":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			shift := strings.HasPrefix(msg.String(), "shift+")
			return a, a.updateGitCursor(1, p, shift)
		}
		if cmd := a.tabNav(1, p); cmd != nil {
			return a, cmd
		}
		if a.tab == TabOverview || a.tab == TabLogs {
			a.projectContentScroll++
			return a, nil
		}
	case "left":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			return a, a.gitFocusPrev()
		}
	case "h", "H":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			return a, a.gitFocusPrev()
		}
	case "right":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			return a, a.gitFocusNext()
		}
	case "l":
		if a.tab == TabGit && a.gitSubview == gitSubviewMain {
			return a, a.gitFocusNext()
		}
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				return a, a.openContainerDetail(c, p.Path)
			}
			return a, nil
		}
		if a.tab != TabContainers || a.containerSubview != containerSubviewDetail {
			// Logs saíram do menu — atalho l vai pra Containers (logs no detalhe).
			a.closeToolClients()
			a.tab = TabContainers
			a.tabCursor = 0
			a.containerSubview = containerSubviewList
		}
	case "enter":
		if a.tab == TabAPI && !a.apiOpen {
			a.openApiClient(p)
			return a, nil
		}
		if a.tab == TabDatabase && !a.dbOpen {
			return a, a.openDbClient(p)
		}
		if a.tab == TabKubernetes && !a.k8sOpen {
			return a, a.openK8sClient(p)
		}
		if a.tab == TabSwarm && !a.swarmOpen {
			return a, a.openSwarmClient(p)
		}
		if a.tab == TabActions && !a.ghaOpen {
			return a, a.openGHAClient(p)
		}
		if a.tab == TabJSON && !a.jsonOpen {
			return a, a.openJsonClient(p)
		}
		if a.tab == TabJWT && !a.jwtOpen {
			return a, a.openJwtClient(p)
		}
		if a.tab == TabNgrok && !a.ngrokOpen {
			return a, a.openNgrokClient(p)
		}
		if a.tab == TabCFTunnel && !a.cfOpen {
			return a, a.openCFClient(p)
		}
		if a.tab == TabJenkins && !a.jenkinsOpen {
			return a, a.openJenkinsClient(p)
		}
		if a.tab == TabNginx && !a.nginxOpen {
			return a, a.openNginxClient(p)
		}
		if a.tab == TabContainers && a.containerSubview == containerSubviewList {
			if c, ok := a.selectedContainer(p); ok {
				if !a.requireDockerContainer(c) {
					return a, nil
				}
				return a, a.openContainerPorts(c)
			}
		}
		if a.tab == TabGit && p.Git != nil && p.Git.IsRepo && a.gitSubview == gitSubviewMain {
			if a.gitFocus == gitFocusBranches {
				branches := a.filteredGitBranches(a.gitBranchesForUI())
				if a.gitBranchCursor < len(branches) {
					return a, a.openGitBranchHistory(p, branches[a.gitBranchCursor].Name)
				}
				return a, nil
			}
			if a.gitFocus == gitFocusCommits {
				commits := a.gitDisplayedCommits()
				if a.gitCommitCursor < len(commits) {
					return a, a.openGitCommitDetail(p, commits[a.gitCommitCursor])
				}
			}
			if a.gitFocus == gitFocusFiles {
				return a, a.openGitFileDiff(p)
			}
			if a.gitFocus == gitFocusCmdLog {
				a.openSelectedGitCmdLogURL()
				return a, nil
			}
		}
	}
	return a, nil
}

func (a *App) tabNav(delta int, p *core.Project) tea.Cmd {
	switch a.tab {
	case TabContainers:
		return a.updateContainerCursor(delta, p)
	}
	return nil
}

func (a *App) currentProject() *core.Project {
	if a.selectedProject == nil {
		return nil
	}
	for _, p := range a.snapshot.Projects {
		if pathsMatch(p.Path, a.selectedProject.Path) {
			cp := p
			a.selectedProject = &cp
			return &cp
		}
	}
	return a.selectedProject
}

func (a *App) currentProjectPath() string {
	if p := a.currentProject(); p != nil {
		return p.Path
	}
	return ""
}

// filteredProjects é a lista do dashboard: busca por texto e, com `p`, só os
// projetos com pendência de git.
func (a *App) filteredProjects() []core.Project {
	projects := a.textFilteredProjects()
	if !a.pendingOnly {
		return projects
	}
	var out []core.Project
	for _, p := range projects {
		if hasPending(p) {
			out = append(out, p)
		}
	}
	return out
}

func (a *App) textFilteredProjects() []core.Project {
	if a.filter == "" {
		return a.snapshot.Projects
	}
	f := strings.ToLower(a.filter)
	var result []core.Project
	for _, p := range a.snapshot.Projects {
		if strings.Contains(strings.ToLower(p.Name), f) ||
			strings.Contains(strings.ToLower(p.Framework.Name), f) ||
			strings.Contains(strings.ToLower(p.Path), f) {
			result = append(result, p)
			continue
		}
		if p.Git != nil && strings.Contains(strings.ToLower(p.Git.Branch), f) {
			result = append(result, p)
			continue
		}
		for _, d := range p.Domains {
			if strings.Contains(strings.ToLower(d.Host), f) {
				result = append(result, p)
				break
			}
		}
	}
	return result
}

func (a *App) View() string {
	if a.quitting {
		return ""
	}

	var content string
	switch {
	case a.themeOn:
		content = a.renderThemePopup(a.renderCurrentView())
	case a.aiPickerOn:
		content = a.renderAIPickerPopup(a.renderCurrentView())
	case a.userCfgOn:
		content = a.renderUserConfigScreen(a.renderCurrentView())
	case a.helpOn:
		content = a.renderHelpScreen(a.renderCurrentView())
	case a.fuzzyOn:
		content = a.renderJump(a.renderCurrentView())
	case a.containerDetailSearchOn:
		content = a.renderContainerDetailSearchPrompt()
	case a.apiSearchOn:
		content = a.renderApiSearchPrompt()
	case a.gitComposeOn:
		content = a.renderGitCompose()
	case a.dockerAddOn:
		content = a.renderDockerAdd()
	case a.gitPromptOn:
		content = a.renderGitPrompt()
	case a.gitConfirmOn:
		content = a.renderGitConfirm()
	case a.dashboardSubview == dashboardSubviewShellReturn && a.view == ViewDashboard:
		content = a.renderFullShellReturn(a.projectShellExitErr)
	case a.containerSubview == containerSubviewShellReturn:
		content = a.renderFullShellReturn(a.containerShellExitErr)
	default:
		content = a.renderCurrentView()
	}
	return paintAppFrame(content, a.width, a.height)
}

func (a *App) renderCurrentView() string {
	switch a.view {
	case ViewProject:
		return a.renderProject()
	case ViewRelax:
		return a.renderRelax()
	default:
		if a.dashboardSubview == dashboardSubviewPorts {
			return a.renderPortsView()
		}
		return a.renderDashboard()
	}
}

func (a *App) renderHeader() string {
	m := a.snapshot.HostMetrics
	title := StyleTitle.Render("DevScope")
	metrics := renderMetricPills(m)
	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, title, "  ", metrics),
		rule(maxInt(a.width-2, 40)),
	)
}

func (a *App) renderProject() string {
	p := a.currentProject()
	if p == nil {
		return a.renderDashboard()
	}
	if a.projectContentTab != a.tab {
		a.projectContentTab = a.tab
		a.projectContentScroll = 0
	}
	if a.tab == TabContainers && a.containerSubview == containerSubviewDetail {
		return a.renderContainerDetail(p)
	}
	if a.tab == TabGit && (a.gitSubview == gitSubviewBranch || a.gitSubview == gitSubviewCommit || a.gitSubview == gitSubviewFileDiff) {
		return a.renderGitTab(p)
	}
	if a.tab == TabAPI && a.apiOpen {
		return a.renderApiTab(p)
	}
	if a.tab == TabDatabase && a.dbOpen {
		return a.renderDbTab(p)
	}
	if a.tab == TabKubernetes && a.k8sOpen {
		return a.renderK8sTab(p)
	}
	if a.tab == TabSwarm && a.swarmOpen {
		return a.renderSwarmTab(p)
	}
	if a.tab == TabJSON && a.jsonOpen {
		return a.renderJsonTab(p)
	}
	if a.tab == TabJWT && a.jwtOpen {
		return a.renderJwtTab(p)
	}
	if a.tab == TabNgrok && a.ngrokOpen {
		return a.renderNgrokTab(p)
	}
	if a.tab == TabCFTunnel && a.cfOpen {
		return a.renderCFTab(p)
	}
	if a.tab == TabJenkins && a.jenkinsOpen {
		return a.renderJenkinsTab(p)
	}
	if a.tab == TabNginx && a.nginxPub != nil {
		return a.renderNginxPublish(p)
	}
	if a.tab == TabNginx && a.nginxOpen {
		return a.renderNginxTab(p)
	}
	if a.tab == TabActions && a.ghaOpen {
		return a.renderGHATab(p)
	}

	if a.tab == TabOverview && !a.overviewDetail {
		return a.renderHub(p)
	}

	sidebar := a.renderProjectSidebar()
	minContent := 36
	if a.projectTiny() {
		minContent = 24
	}
	sidebarW := lipgloss.Width(sidebar)
	a.gitCmdLogOffsetX = sidebarW + 1 // gap between sidebar and content
	contentWidth := maxInt(minContent, a.width-sidebarW-3)
	panelH := a.projectPanelHeight()
	accent := tabAccentColor(a.tab)

	originalWidth := a.width
	originalPanel := StylePanel
	a.width = contentWidth
	StylePanel = StylePanel.
		Width(maxInt(40, contentWidth-6)).
		BorderForeground(accent)
	content := a.renderTabContent(p)
	a.width = originalWidth
	StylePanel = originalPanel
	moduleDash := a.tab == TabOverview || a.tab == TabLogs || a.tab == TabWorktrees || a.tab == TabTasks || a.tab == TabReleases || a.tab == TabCloudflare ||
		(a.tab == TabGit && a.gitSubview == gitSubviewMain) ||
		(a.tab == TabContainers && (a.containerSubview == containerSubviewList || a.containerSubview == containerSubviewPorts)) ||
		(a.tab == TabAPI && !a.apiOpen) || (a.tab == TabDatabase && !a.dbOpen) ||
		(a.tab == TabKubernetes && !a.k8sOpen) || (a.tab == TabSwarm && !a.swarmOpen) ||
		(a.tab == TabJSON && !a.jsonOpen) || (a.tab == TabJWT && !a.jwtOpen) ||
		(a.tab == TabNgrok && !a.ngrokOpen) || (a.tab == TabCFTunnel && !a.cfOpen) ||
		(a.tab == TabJenkins && !a.jenkinsOpen) || (a.tab == TabActions && !a.ghaOpen) ||
		(a.tab == TabNginx && !a.nginxOpen)
	switch {
	case moduleDash:
		content = lipgloss.Place(contentWidth, panelH, lipgloss.Left, lipgloss.Top, content)
	case a.tab == TabContainers && a.containerSubview == containerSubviewDetail:
		content = fitProjectPanel(content, contentWidth, panelH)
	default:
		content = a.renderProjectPanel(content, contentWidth, panelH)
	}

	compact := a.projectCompact()
	hints := a.projectHints(compact)

	// Dual-pane shell: brand e métricas ficam no rail e no dashboard — sem
	// barra de topo aqui.
	layout := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, " ", content)
	if compact {
		return lipgloss.JoinVertical(lipgloss.Left,
			layout,
			a.renderStatusBar(hints),
		)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		layout,
		"",
		a.renderStatusBar(hints),
	)
}

func (a *App) projectPanelHeight() int {
	if a.height <= 0 {
		return 20
	}
	// VS Code / split terminals: use almost all rows (status bar = 1).
	if a.projectTiny() {
		return maxInt(6, a.height-1)
	}
	if a.projectCompact() {
		return maxInt(8, a.height-2)
	}
	// Sem barra de topo: sobra só o espaçador e a status bar.
	return maxInt(10, a.height-3)
}

func (a *App) renderProjectPanel(content string, width, height int) string {
	lines := strings.Split(content, "\n")
	if len(lines) < 2 {
		return lipgloss.Place(width, height, lipgloss.Left, lipgloss.Top, content)
	}

	top, bottom := lines[0], lines[len(lines)-1]
	body := lines[1 : len(lines)-1]
	for len(body) > 0 && strings.TrimSpace(ansi.Strip(body[0])) == "" {
		body = body[1:]
	}
	for len(body) > 0 && strings.TrimSpace(ansi.Strip(body[len(body)-1])) == "" {
		body = body[:len(body)-1]
	}

	bodyHeight := maxInt(1, height-4)
	maxScroll := maxInt(0, len(body)-bodyHeight)
	if a.projectContentScroll > maxScroll {
		a.projectContentScroll = maxScroll
	}
	start := a.projectContentScroll
	end := minInt(start+bodyHeight, len(body))

	rendered := []string{
		top,
		projectPanelIndicator(width, start > 0, fmt.Sprintf("↑ %d linhas", start)),
	}
	rendered = append(rendered, body[start:end]...)
	for len(rendered) < height-2 {
		rendered = append(rendered, projectPanelIndicator(width, false, ""))
	}
	rendered = append(rendered,
		projectPanelIndicator(width, end < len(body), fmt.Sprintf("↓ %d linhas", len(body)-end)),
		bottom,
	)
	return strings.Join(rendered, "\n")
}

func projectPanelIndicator(width int, visible bool, text string) string {
	if width < 4 {
		return ""
	}
	content := ""
	if visible {
		content = StyleMuted.Render(" " + text)
	}
	inside := lipgloss.NewStyle().
		Width(width - 2).
		Background(ColorBgPanel).
		Render(content)
	border := lipgloss.NewStyle().Foreground(ColorBorder).Render("│")
	return border + inside + border
}

func fitProjectPanel(content string, width, height int) string {
	lines := strings.Split(content, "\n")
	if len(lines) < 2 {
		return lipgloss.Place(width, height, lipgloss.Left, lipgloss.Top, content)
	}

	top, bottom := lines[0], lines[len(lines)-1]
	body := lines[1 : len(lines)-1]
	if len(body) > height-2 {
		body = body[:height-2]
	}
	for len(body) < height-2 {
		body = append(body, projectPanelIndicator(width, false, ""))
	}
	return strings.Join(append(append([]string{top}, body...), bottom), "\n")
}

func (a *App) renderTabContent(p *core.Project) string {
	switch a.tab {
	case TabGit:
		return a.renderGitTab(p)
	case TabWorktrees:
		return a.renderWorktreesTab(p)
	case TabTasks:
		return a.renderTasksTab(p)
	case TabReleases:
		return a.renderReleasesTab(p)
	case TabCloudflare:
		return a.renderCloudflareTab(p)
	case TabContainers:
		return a.renderContainersTab(p)
	case TabLogs:
		return a.renderLogsTab(p)
	case TabAPI:
		return a.renderApiLanding(p)
	case TabDatabase:
		return a.renderDbLanding(p)
	case TabKubernetes:
		return a.renderK8sLanding(p)
	case TabSwarm:
		return a.renderSwarmLanding(p)
	case TabJSON:
		return a.renderJsonLanding(p)
	case TabJWT:
		return a.renderJwtLanding(p)
	case TabNgrok:
		return a.renderNgrokLanding(p)
	case TabCFTunnel:
		return a.renderCFLanding(p)
	case TabJenkins:
		return a.renderJenkinsLanding(p)
	case TabNginx:
		return a.renderNginxLanding(p)
	case TabActions:
		return a.renderGHALanding(p)
	default:
		return a.renderOverviewTab(p)
	}
}

func (a *App) helpViewport() int {
	if a.height <= 0 {
		return 12
	}
	return maxInt(8, a.height-10)
}

func (a *App) openThemePicker() {
	a.themeOn = true
	a.themePrevious = CurrentTheme()
	a.themeCursor = ThemeIndex(a.themePrevious)
	ApplyTheme(Themes[a.themeCursor].ID)
}

func (a *App) updateThemePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "T", "q":
		ApplyTheme(a.themePrevious)
		a.themeOn = false
		a.statusMsg = "theme cancelado"
	case "up", "k":
		if a.themeCursor > 0 {
			a.themeCursor--
			ApplyTheme(Themes[a.themeCursor].ID)
		}
	case "down", "j":
		if a.themeCursor < len(Themes)-1 {
			a.themeCursor++
			ApplyTheme(Themes[a.themeCursor].ID)
		}
	case "enter", " ":
		name := Themes[a.themeCursor].ID
		ApplyTheme(name)
		if a.cfg != nil {
			a.cfg.UI.Theme = name
		}
		if err := config.SaveUserTheme(name); err != nil {
			a.statusMsg = "theme save falhou: " + err.Error()
		} else {
			a.statusMsg = "theme salvo → " + name
		}
		a.themeOn = false
		a.themePrevious = name
	}
	return a, nil
}

func (a *App) renderThemePopup(background string) string {
	lines := []string{
		StyleSection.Render("Themes"),
		StyleMuted.Render("↑↓ preview  ·  enter salva  ·  esc cancela"),
		"",
	}
	for i, t := range Themes {
		mark := "  "
		label := StyleNormal.Render(fmt.Sprintf("%-14s", t.Label)) + StyleMuted.Render("  "+t.Desc)
		if i == a.themeCursor {
			mark = StyleSelected.Render("▸ ")
			label = StyleSelected.Render(fmt.Sprintf("%-14s", t.Label)) + "  " + StyleMuted.Render(t.Desc)
		} else if t.ID == a.themePrevious {
			mark = StyleHealthy.Render("● ")
		}
		sw := swatch(t.pal.Bg) + swatch(t.pal.Primary) + swatch(t.pal.Accent) + swatch(t.pal.Pink) + swatch(t.pal.Success)
		lines = append(lines, mark+sw+"  "+label)
	}
	lines = append(lines, "", StyleMuted.Render("salvo em ~/.config/devscope/config.yaml  ·  Shift+C edita o arquivo"))
	boxWidth := minInt(72, maxInt(48, a.width-6))
	box := StylePanel.Width(boxWidth).Background(ColorBgPanel).Render(strings.Join(lines, "\n"))
	return overlayCentered(background, box, a.width, a.height)
}

func overlayCentered(background, popup string, width, height int) string {
	if width <= 0 || height <= 0 {
		return popup
	}
	popupWidth := lipgloss.Width(popup)
	popupLines := strings.Split(popup, "\n")
	x := maxInt(0, (width-popupWidth)/2)
	y := maxInt(0, (height-len(popupLines))/2)

	backgroundLines := strings.Split(ansi.Strip(background), "\n")
	for len(backgroundLines) < height {
		backgroundLines = append(backgroundLines, "")
	}
	// O fundo apaga: o olho vai para a janela, e o contexto continua lá.
	dim := StyleMuted.Faint(true)
	for i, line := range backgroundLines {
		if i < y || i >= y+len(popupLines) {
			backgroundLines[i] = dim.Render(line)
		}
	}
	for i, popupLine := range popupLines {
		row := y + i
		if row >= len(backgroundLines) {
			break
		}
		line := backgroundLines[row]
		left := padRight(cellSlice(line, 0, x), x)
		rightWidth := maxInt(0, width-x-popupWidth)
		right := padRight(cellSlice(line, x+popupWidth, width), rightWidth)
		backgroundLines[row] = dim.Render(left) + onPanel(popupLine) + dim.Render(right)
	}
	return strings.Join(backgroundLines, "\n")
}

func cellSlice(s string, start, end int) string {
	var out strings.Builder
	column := 0
	for _, r := range s {
		w := runewidth.RuneWidth(r)
		if column >= end {
			break
		}
		if column >= start && column+w <= end {
			out.WriteRune(r)
		}
		column += w
	}
	return out.String()
}

func (a *App) renderStatusBar(hints string) string {
	// A idade da varredura saiu daqui: era um número em inglês mudando a cada
	// segundo no canto de TODA tela, custando dezoito colunas de dicas. Ele já
	// vive no cabeçalho da tela inicial ("varrido há N"), que é onde a
	// frescura do dado decide alguma coisa.
	text := hints
	if a.statusMsg != "" {
		text = lipgloss.NewStyle().Foreground(ColorHighlight).Bold(true).Render(a.statusMsg) + StyleMuted.Render("   ·   ") + hints
	}
	// Corta aqui, com reticência. Sem isso quem cortava era o cropBlock da
	// moldura do app, que fatia na coluna exata da tela e deixa a última dica
	// pela metade ("esc ba"): parece bug, não parece fim de linha.
	// truncateVisible, não truncate: as dicas chegam estilizadas, e cortar por
	// runa partia o escape no meio ("[38;2;1…" na tela).
	mode := pill(a.modeLabel())
	w := a.width
	if w <= 0 {
		w = 80
	}
	return onPanel(padRightVisible(mode+" "+truncateVisible(text, maxInt(1, w-lipgloss.Width(mode)-1)), w))
}

// modeLabel é a pílula da barra de status: em que módulo o teclado está.
func (a *App) modeLabel() (string, lipgloss.Color) {
	switch {
	case a.view == ViewRelax:
		return "RELAX", ColorSuccess
	case a.view != ViewProject:
		return "LISTA", ColorPrimary
	}
	return tabGlyph(a.tab) + " " + strings.ToUpper(a.tab.String()), tabAccentColor(a.tab)
}

// ─── dicas da barra de status ───────────────────────────────────────────────

// moduleClientOpen diz se o cliente do módulo já está aberto — quando não está,
// a landing anuncia o `enter` que entra nele.
func (a *App) moduleClientOpen(t Tab) bool {
	switch t {
	case TabAPI:
		return a.apiOpen
	case TabDatabase:
		return a.dbOpen
	case TabKubernetes:
		return a.k8sOpen
	case TabSwarm:
		return a.swarmOpen
	case TabJSON:
		return a.jsonOpen
	case TabJWT:
		return a.jwtOpen
	case TabNgrok:
		return a.ngrokOpen
	case TabCFTunnel:
		return a.cfOpen
	case TabJenkins:
		return a.jenkinsOpen
	case TabNginx:
		return a.nginxOpen
	case TabActions:
		return a.ghaOpen
	}
	return true
}

// projectHints monta a barra de status da visão de projeto.
//
// Eram cento e trinta linhas com a MESMA cadeia de catorze `if` escrita duas
// vezes — uma para a tela larga e outra para a compacta — e as duas usavam
// palavras diferentes para a mesma tecla: "pgup/pgdown scroll" virava "↑↓/pg
// scroll", "tab/shift+tab módulo" virava "tab módulo", "q quit" virava "? help".
// Trocar de terminal trocava o nome dos atalhos.
//
// Agora é UMA lista, ordenada por importância, e a tela estreita DESCARTA do
// fim em vez de reescrever (docs/DESIGN.md §2.3). O que se lê em 200 colunas é
// o começo do que se lê em 80.
func (a *App) projectHints(compact bool) string {
	var items [][2]string

	// A ação do contexto vem primeiro: é a que o usuário quer agora.
	switch {
	case a.gitBranchFilterOn:
		return fitKeybinds(a.hintWidth(),
			[2]string{"digite", "filtrar branch"},
			[2]string{"enter", "aplicar"},
			[2]string{"esc", "limpar"})
	case a.tab == TabGit && a.gitSubview == gitSubviewMain:
		items = append(items,
			[2]string{"←→", "painéis"},
			[2]string{"shift+↑↓", "intervalo"},
			[2]string{"b", "filtrar"})
	case a.tab == TabContainers && a.containerSubview == containerSubviewDetail:
		items = append(items, [2]string{"←→", "abas"}, [2]string{"↑↓", "rolar"})
	case a.tab == TabContainers && a.containerSubview == containerSubviewPorts:
		items = append(items,
			[2]string{"↑↓", "porta"}, [2]string{"enter", "prévia"},
			[2]string{"o", "browser"}, [2]string{"x", "fechar"})
	case a.tab == TabContainers:
		items = append(items, [2]string{"↑↓", "lista"})
	case a.tab == TabOverview && a.overviewDetail:
		items = append(items, [2]string{"v", "áreas"}, [2]string{"x", "limpar disco"}, [2]string{"r", "atualizar"})
	case a.tab == TabOverview:
		items = append(items, [2]string{"1-4", "área"}, [2]string{"↑↓", "módulo"}, [2]string{"enter", "abrir"},
			[2]string{"/", "ir para"}, [2]string{"v", "detalhes"})
	case !a.moduleClientOpen(a.tab):
		items = append(items, [2]string{"enter", "abrir " + a.tab.String()})
	}

	// Navegação entre módulos e saída fecham a lista, sempre nesta ordem.
	items = append(items,
		[2]string{"tab", "módulo"},
		[2]string{"t", "módulos"},
		[2]string{"pgup/pgdown", "rolar"},
		[2]string{"esc", "voltar"},
		[2]string{"?", "ajuda"},
		[2]string{"q", "sair"})
	return fitKeybinds(a.hintWidth(), items...)
}

// hintWidth é o que sobra para a barra depois do prefixo "scanned Ns ago".
func (a *App) hintWidth() int {
	w := a.width
	if w <= 0 {
		w = 80
	}
	return maxInt(20, w-24)
}
