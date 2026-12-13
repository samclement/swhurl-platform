package archtest

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"testing"
)

// Step binds an exported capability function to the operations or classified verbs it serves,
// and to the exact transport functions allowed to reference it. Empty Callers means it is
// currently capability-internal, not permission for any transport caller.
type Step struct {
	Resolutions []string
	Callers     []string
}

// Steps is reviewed contract data, not a baseline: new exported capability functions and new
// transport references both need an explicit binding. No permission follows a wrapper call.
var Steps = map[string]Step{
	"apps.Allows":                  {[]string{"operation:allow"}, []string{"cmd/swhurl-v2.cli.appAllow", "cmd/swhurl-v2.cli.appDisallow", "cmd/swhurl-v2.cli.runAllows"}},
	"apps.Calls":                   {[]string{"operation:connect", "operation:disconnect"}, []string{"cmd/swhurl-v2.cli.appConnect", "cmd/swhurl-v2.cli.appDisconnect", "cmd/swhurl-v2.cli.runCalls"}},
	"apps.Create":                  {[]string{"operation:new"}, nil},
	"apps.CreateIn":                {[]string{"operation:new"}, []string{"cmd/swhurl-v2.cli.create", "cmd/swhurl-v2.cli.runCreate"}},
	"apps.Created.Summary":         {[]string{"operation:new"}, []string{"cmd/swhurl-v2.cli.runCreate"}},
	"apps.Edit":                    {[]string{"operation:scale", "operation:expose", "operation:connect", "operation:disconnect", "operation:allow", "operation:egress"}, nil},
	"apps.EditIn":                  {[]string{"operation:scale", "operation:expose", "operation:connect", "operation:disconnect", "operation:allow", "operation:egress"}, []string{"cmd/swhurl-v2.cli.applySetting", "cmd/swhurl-v2.cli.runAllows", "cmd/swhurl-v2.cli.runCalls", "cmd/swhurl-v2.cli.runEgress", "cmd/swhurl-v2.cli.runRecordStep", "cmd/swhurl-v2.cli.runSubscriptions"}},
	"apps.Edition.Summary":         {[]string{"operation:new", "operation:scale", "operation:expose", "operation:team", "operation:remove", "operation:connect", "operation:disconnect", "operation:allow", "operation:egress"}, []string{"cmd/swhurl-v2.cli.applySetting", "cmd/swhurl-v2.cli.runAllows", "cmd/swhurl-v2.cli.runCalls", "cmd/swhurl-v2.cli.runEgress", "cmd/swhurl-v2.cli.runRecordStep", "cmd/swhurl-v2.cli.runSubscriptions"}},
	"apps.Egress":                  {[]string{"operation:egress"}, []string{"cmd/swhurl-v2.changeSpec.settings", "cmd/swhurl-v2.cli.appEgress", "cmd/swhurl-v2.cli.runEgress"}},
	"apps.Exposure":                {[]string{"operation:expose"}, []string{"cmd/swhurl-v2.changeSpec.settings", "cmd/swhurl-v2.cli.appExpose"}},
	"apps.Memory":                  {[]string{"operation:scale"}, []string{"cmd/swhurl-v2.changeSpec.settings", "cmd/swhurl-v2.cli.appMemory"}},
	"apps.Refusal.Error":           {[]string{"operation:new", "operation:scale", "operation:expose", "operation:team", "operation:remove", "operation:connect", "operation:disconnect", "operation:allow", "operation:egress"}, nil},
	"apps.Removal.Summary":         {[]string{"operation:remove"}, []string{"cmd/swhurl-v2.cli.remove", "cmd/swhurl-v2.cli.runRecordStep"}},
	"apps.Remove":                  {[]string{"operation:remove"}, nil},
	"apps.RemoveIn":                {[]string{"operation:remove"}, []string{"cmd/swhurl-v2.cli.remove", "cmd/swhurl-v2.cli.runRecordStep"}},
	"apps.Replicas":                {[]string{"operation:scale"}, []string{"cmd/swhurl-v2.changeSpec.settings", "cmd/swhurl-v2.cli.appScale"}},
	"apps.SetTeam":                 {[]string{"operation:team"}, nil},
	"apps.SetTeamIn":               {[]string{"operation:team"}, []string{"cmd/swhurl-v2.cli.applyTeam", "cmd/swhurl-v2.cli.runRecordStep"}},
	"apps.Setting.AppLevel":        {[]string{"operation:new", "operation:scale", "operation:expose", "operation:team", "operation:remove", "operation:connect", "operation:disconnect", "operation:allow", "operation:egress"}, []string{"cmd/swhurl-v2.cli.applySetting", "cmd/swhurl-v2.cli.runRecordStep"}},
	"apps.Status":                  {[]string{"verb:status"}, []string{"cmd/swhurl-v2.cli.observeLive", "cmd/swhurl-v2.cli.prepareRestore"}},
	"apps.StatusAll":               {[]string{"verb:status"}, []string{"cmd/swhurl-v2.cli.statusAll"}},
	"apps.Subscriptions":           {[]string{"operation:connect", "operation:disconnect"}, []string{"cmd/swhurl-v2.cli.appSubscribe", "cmd/swhurl-v2.cli.appUnsubscribe", "cmd/swhurl-v2.cli.runSubscriptions"}},
	"apps.TeamChange.Summary":      {[]string{"operation:team"}, []string{"cmd/swhurl-v2.cli.applyTeam", "cmd/swhurl-v2.cli.runRecordStep"}},
	"apps/rules.CheckTemplateSize": {[]string{"verb:app-repo", "verb:app-template prepare", "verb:app-template render"}, nil},
	"apps/rules.SelectTemplate":    {[]string{"verb:app-repo", "verb:app-template render", "verb:app-template prepare"}, []string{"cmd/swhurl-v2.cli.renderAppTemplate", "cmd/swhurl-v2.cli.prepareAppTemplate"}},
	"apps/rules.TemplateSelection.AnswersLine":        {[]string{"verb:app-repo", "verb:app-template prepare"}, nil},
	"apps/rules.TemplateSelection.AppName":            {[]string{"verb:app-repo", "verb:app-template prepare"}, nil},
	"apps/rules.TemplateSelection.ProvenanceFile":     {[]string{"verb:app-repo", "verb:app-template prepare"}, nil},
	"apps/rules.TemplateSelection.Render":             {[]string{"verb:app-repo", "verb:app-template prepare", "verb:app-template render"}, []string{"cmd/swhurl-v2.cli.renderAppTemplate"}},
	"apps/rules.UnsafeTemplatePath.Error":             {[]string{"verb:app-repo", "verb:app-template render"}, nil},
	"apps/rules.ValidTemplatePin":                     {[]string{"verb:app-repo", "verb:app-template render"}, []string{"adapters/git.Command.FetchTemplate"}},
	"apps/rules.ValidateTemplatePath":                 {[]string{"verb:app-repo", "verb:app-template render"}, []string{"adapters/files.listTemplate", "adapters/files.writeTemplateFile", "adapters/git.templateEntry"}},
	"apps/rules.templateOutput.Write":                 {[]string{"verb:app-repo", "verb:app-template prepare", "verb:app-template render"}, nil},
	"apps/rules.ExposeDeclaration":                    {[]string{"operation:expose"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"apps/rules.NewDeclaration":                       {[]string{"operation:new"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"apps/rules.RemoveDeclaration":                    {[]string{"operation:remove"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"apps/rules.ScaleDeclaration":                     {[]string{"operation:scale"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"apps/rules.TeamDeclaration":                      {[]string{"operation:team"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"connectivity/rules.Allocation":                   {[]string{"operation:egress", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.Allow":                        {[]string{"operation:allow"}, []string{"cmd/swhurl-v2.cli.appAllow", "cmd/swhurl-v2.cli.appDisallow", "cmd/swhurl-v2.cli.runAllows"}},
	"connectivity/rules.AllowDeclaration":             {[]string{"operation:allow"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"connectivity/rules.Connect":                      {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, []string{"cmd/swhurl-v2.cli.appConnect", "cmd/swhurl-v2.cli.appDisconnect", "cmd/swhurl-v2.cli.appSubscribe", "cmd/swhurl-v2.cli.appUnsubscribe", "cmd/swhurl-v2.cli.runCalls", "cmd/swhurl-v2.cli.runSubscriptions"}},
	"connectivity/rules.ConnectDeclaration":           {[]string{"operation:connect"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"connectivity/rules.ConnectionsOf":                {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.DecodeConnectionsDocument":    {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, []string{"cmd/swhurl-v2.cli.statusSharedDocuments"}},
	"connectivity/rules.DecodeEgressDocument":         {[]string{"operation:egress", "operation:promote", "verb:records render", "verb:status"}, []string{"cmd/swhurl-v2.cli.allocation", "cmd/swhurl-v2.cli.statusSharedDocuments"}},
	"connectivity/rules.DisconnectDeclaration":        {[]string{"operation:disconnect"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"connectivity/rules.Egress":                       {[]string{"operation:egress", "verb:records render", "verb:status"}, []string{"cmd/swhurl-v2.cli.appEgress", "cmd/swhurl-v2.cli.runEgress"}},
	"connectivity/rules.EgressDeclaration":            {[]string{"operation:egress"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"connectivity/rules.EncodeConnectionsDocument":    {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.EncodeEgressDocument":         {[]string{"operation:egress", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.EventUsers":                   {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.EventsKey":                    {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.InstanceEgress":               {[]string{"operation:egress", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.Offers.APIText":               {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.Offers.EventText":             {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.Refusal.Error":                {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.Resolve":                      {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules.SubscribersOf":                {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/calls.Error.Error":            {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/calls.Resolve":                {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/events.Consumer":              {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/events.Error.Error":           {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/events.Object":                {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/events.Resolve":               {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/events.Stream":                {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"connectivity/rules/events.Subject":               {[]string{"operation:connect", "operation:disconnect", "operation:allow", "verb:records render", "verb:status"}, nil},
	"console.ActivityFacts.Pull":                      {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.pull"}},
	"console.ActivityOf":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readActivity"}},
	"console.AllowsStep.Operation":                    {[]string{"verb:console"}, nil},
	"console.AllowsStep.Quote":                        {[]string{"verb:console"}, nil},
	"console.AppStack":                                {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.stacksOf"}},
	"console.BranchTarget":                            {[]string{"verb:console"}, nil},
	"console.Bundle.Cached":                           {[]string{"verb:console"}, nil},
	"console.Bundle.Held":                             {[]string{"verb:console"}, nil},
	"console.Bundle.Revision":                         {[]string{"verb:console"}, nil},
	"console.Bundle.Tree":                             {[]string{"verb:console"}, nil},
	"console.CallsStep.Operation":                     {[]string{"verb:console"}, nil},
	"console.CallsStep.Quote":                         {[]string{"verb:console"}, nil},
	"console.Change.Allows":                           {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.openChange"}},
	"console.Change.Branch":                           {[]string{"verb:console"}, nil},
	"console.Change.CheckFlags":                       {[]string{"verb:console"}, []string{"cmd/swhurl-v2.changeSpec.input"}},
	"console.Change.Heading":                          {[]string{"verb:console"}, nil},
	"console.Change.Owns":                             {[]string{"verb:console"}, nil},
	"console.Change.Steps":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.changeApplied"}},
	"console.Change.Target":                           {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.proposeTeam", "cmd/swhurl-v2.consoleServer.startAppChange"}},
	"console.Change.Team":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.changeSpec.given", "cmd/swhurl-v2.changeSpec.request", "cmd/swhurl-v2.cli.openChange"}},
	"console.ChangeJobViewOf":                         {[]string{"verb:console"}, nil},
	"console.ChangeNamed":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.changeSpec.input", "cmd/swhurl-v2.consoleServer.openNewApp", "cmd/swhurl-v2.consoleServer.proposeTeam", "cmd/swhurl-v2.consoleServer.startAppChange"}},
	"console.ChangeViewOf":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readApp"}},
	"console.ChangeWork":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.proposeTeam", "cmd/swhurl-v2.consoleServer.startAppChange"}},
	"console.Changes":                                 {[]string{"verb:console"}, nil},
	"console.ConsoleChanges":                          {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readApp"}},
	"console.ConsoleJobs":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.jobsOf"}},
	"console.ConsoleRenders":                          {[]string{"verb:console"}, nil},
	"console.ConsoleTeamInput":                        {[]string{"verb:console"}, nil},
	"console.CreateStep.Operation":                    {[]string{"verb:console"}, nil},
	"console.CreateStep.Quote":                        {[]string{"verb:console"}, nil},
	"console.Declarations":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.api"}},
	"console.DeployStep.Operation":                    {[]string{"verb:console"}, nil},
	"console.DeployStep.Quote":                        {[]string{"verb:console"}, nil},
	"console.DesiredVariables":                        {[]string{"verb:console"}, nil},
	"console.EgressStep.Operation":                    {[]string{"verb:console"}, nil},
	"console.EgressStep.Quote":                        {[]string{"verb:console"}, nil},
	"console.FilterTarball":                           {[]string{"verb:console"}, []string{"cmd/swhurl-v2.localConsole.Tree"}},
	"console.Finishable":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.jobToFinish"}},
	"console.FlagDocument":                            {[]string{"verb:console"}, nil},
	"console.FlagStore.Card":                          {[]string{"verb:app flag set", "verb:app flag clear"}, []string{"cmd/swhurl-v2.consoleServer.reads"}},
	"console.FlagStore.Change":                        {[]string{"verb:app flag set", "verb:app flag clear"}, []string{"cmd/swhurl-v2.consoleServer.changeFlag"}},
	"console.FlagView":                                {[]string{"verb:console"}, nil},
	"console.JobPageOf":                               {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readJob"}},
	"console.JobStore.Alive":                          {[]string{"verb:console"}, nil},
	"console.JobStore.Load":                           {[]string{"verb:console"}, nil},
	"console.JobStore.Save":                           {[]string{"verb:console"}, nil},
	"console.Jobs.Capture":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.capture"}},
	"console.Jobs.Drain":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.run"}},
	"console.Jobs.Get":                                {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.jobToFinish"}},
	"console.Jobs.Reach":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.reach"}},
	"console.Jobs.Recent":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.jobToFinish", "cmd/swhurl-v2.consoleServer.jobsOf"}},
	"console.Jobs.Start":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.newRepo", "cmd/swhurl-v2.consoleServer.proposeTeam", "cmd/swhurl-v2.consoleServer.resumeJob", "cmd/swhurl-v2.consoleServer.startAppChange", "cmd/swhurl-v2.consoleServer.startUnit"}},
	"console.MergePlanFor":                            {[]string{"verb:console"}, nil},
	"console.MergeTarget":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.mergeTarget"}},
	"console.NewAppChange":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.openNewApp"}},
	"console.NewAppRead.Callable":                     {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.newRepo"}},
	"console.NewAppRead.Offered":                      {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.newRepo"}},
	"console.NewAppWork":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.newRepo", "cmd/swhurl-v2.consoleServer.resumeJob"}},
	"console.NewJobs":                                 {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.startJobs"}},
	"console.Offers":                                  {[]string{"verb:console"}, nil},
	"console.OpenPullViewOf":                          {[]string{"verb:console"}, nil},
	"console.OpenPulls":                               {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.consolePulls"}},
	"console.OperationNamed":                          {[]string{"verb:console"}, nil},
	"console.ParseConsoleBranch":                      {[]string{"verb:console"}, nil},
	"console.PlatformOf":                              {[]string{"verb:console"}, nil},
	"console.PromoteStep.Operation":                   {[]string{"verb:console"}, nil},
	"console.PromoteStep.Quote":                       {[]string{"verb:console"}, nil},
	"console.PromotionReview":                         {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.promotion"}},
	"console.Publish":                                 {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.changeApplied"}},
	"console.PullTrack":                               {[]string{"verb:console"}, nil},
	"console.PullsFor":                                {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.pending", "cmd/swhurl-v2.consoleServer.promotion"}},
	"console.Redactor.Add":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.proposeTeam", "cmd/swhurl-v2.newConsoleServer"}},
	"console.Redactor.Redact":                         {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.startJobs"}},
	"console.Refusal.Error":                           {[]string{"verb:console"}, nil},
	"console.RemoveStep.Operation":                    {[]string{"verb:console"}, nil},
	"console.RemoveStep.Quote":                        {[]string{"verb:console"}, nil},
	"console.RenderStep.Operation":                    {[]string{"verb:console"}, nil},
	"console.RenderStep.Quote":                        {[]string{"verb:console"}, nil},
	"console.Request.Name":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.changeApplied"}},
	"console.Resumable":                               {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.jobToFinish"}},
	"console.Server.AppChange":                        {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.startAppChange"}},
	"console.Server.AppPage":                          {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readApp"}},
	"console.Server.AppRow":                           {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.app"}},
	"console.Server.Apps":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.apps"}},
	"console.Server.Catalogue":                        {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.catalogue"}},
	"console.Server.Checks":                           {[]string{"verb:console"}, nil},
	"console.Server.Dashboards":                       {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.dashboardsOf"}},
	"console.Server.Egress":                           {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.egress"}},
	"console.Server.MainRenders":                      {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.mainRenders"}},
	"console.Server.NewApp":                           {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.newApp", "cmd/swhurl-v2.consoleServer.newAppRefusal", "cmd/swhurl-v2.consoleServer.newRepo", "cmd/swhurl-v2.consoleServer.resumeJob"}},
	"console.Server.Overview":                         {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.overview"}},
	"console.Server.PinnedTree":                       {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.pinnedTree"}},
	"console.Server.Platform":                         {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.platform"}},
	"console.Server.Rows":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readRows"}},
	"console.Server.RowsByInstance":                   {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.rowsByInstance"}},
	"console.Server.Teams":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.readTeams"}},
	"console.Server.UnitPage":                         {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.unit"}},
	"console.Server.Units":                            {[]string{"verb:console"}, nil},
	"console.SettingStep.Operation":                   {[]string{"verb:console"}, nil},
	"console.SettingStep.Quote":                       {[]string{"verb:console"}, nil},
	"console.Settings":                                {[]string{"verb:console"}, nil},
	"console.Site":                                    {[]string{"verb:console"}, nil},
	"console.Source.Files":                            {[]string{"verb:console"}, []string{"cmd/swhurl-v2.tracedSource.Files"}},
	"console.Source.Revision":                         {[]string{"verb:console"}, []string{"cmd/swhurl-v2.tracedSource.Revision"}},
	"console.Source.Tree":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.tracedSource.Tree"}},
	"console.SourceOf.Files":                          {[]string{"verb:console"}, nil},
	"console.SourceOf.Revision":                       {[]string{"verb:console"}, nil},
	"console.SourceOf.Tree":                           {[]string{"verb:console"}, nil},
	"console.SplitNames":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.newAppReady", "cmd/swhurl-v2.consoleServer.newRepo"}},
	"console.StackCatalogue":                          {[]string{"verb:console"}, nil},
	"console.Step.Operation":                          {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.runStep"}},
	"console.Step.Quote":                              {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.changeApplied"}},
	"console.SubscriptionsStep.Operation":             {[]string{"verb:console"}, nil},
	"console.SubscriptionsStep.Quote":                 {[]string{"verb:console"}, nil},
	"console.TeamRegistry":                            {[]string{"verb:console"}, nil},
	"console.TeamStep.Operation":                      {[]string{"verb:console"}, nil},
	"console.TeamStep.Quote":                          {[]string{"verb:console"}, nil},
	"console.UnitPageOf":                              {[]string{"verb:console"}, nil},
	"console.UnitWork":                                {[]string{"verb:console"}, []string{"cmd/swhurl-v2.consoleServer.startUnit"}},
	"console.WorkingCopy":                             {[]string{"verb:console"}, []string{"cmd/swhurl-v2.cli.changeApplied"}},
	"delivery.DeployAll":                              {[]string{"operation:deploy"}, []string{"cmd/swhurl-v2.cli.deployRecords"}},
	"delivery.DeployImage":                            {[]string{"operation:deploy"}, []string{"cmd/swhurl-v2.cli.deploy"}},
	"delivery.DeployIn":                               {[]string{"operation:deploy"}, []string{"cmd/swhurl-v2.cli.runStep"}},
	"delivery.FluxWait":                               {[]string{"verb:flux-wait"}, []string{"cmd/swhurl-v2.cli.fluxWait"}},
	"delivery.PlanPromotion":                          {[]string{"operation:promote"}, []string{"cmd/swhurl-v2.consoleServer.promotion"}},
	"delivery.Promote":                                {[]string{"operation:promote"}, nil},
	"delivery.PromoteFirstIn":                         {[]string{"operation:promote"}, []string{"cmd/swhurl-v2.cli.promoteIn"}},
	"delivery.PromoteIn":                              {[]string{"operation:promote"}, nil},
	"delivery.Promotion.Summary":                      {[]string{"operation:promote"}, []string{"cmd/swhurl-v2.cli.promote", "cmd/swhurl-v2.cli.runStep"}},
	"delivery.Refusal.Error":                          {[]string{"operation:deploy", "operation:promote"}, nil},
	"delivery/rules.ChangeScope.Validate":             {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.Changes.Validate":                 {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.CurrentnessOf":                    {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.DecodeChanges":                    {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, []string{"cmd/swhurl-v2.cli.statusChanges"}},
	"delivery/rules.DeployDeclaration":                {[]string{"operation:deploy"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"delivery/rules.DeploymentHealthOf":               {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.Error.Error":                      {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.FirstProductionNeedsVolumeSize":   {[]string{"operation:promote"}, nil},
	"delivery/rules.FluxUnitAt":                       {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.ImageMetadataOf":                  {[]string{"operation:deploy"}, nil},
	"delivery/rules.PromoteDeclaration":               {[]string{"operation:promote"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"delivery/rules.PromotionReadiness":               {[]string{"operation:promote"}, nil},
	"delivery/rules.ReleaseHealthOf":                  {[]string{"verb:status", "verb:verify", "verb:notifications-check"}, nil},
	"delivery/rules.RequestedImage":                   {[]string{"operation:deploy"}, nil},
	"delivery/rules.SelectPromotion":                  {[]string{"operation:promote"}, nil},
	"delivery/rules.StartProduction":                  {[]string{"operation:promote"}, nil},
	"health.Platform":                                 {[]string{"verb:verify"}, []string{"cmd/swhurl-v2.cli.verifyCluster"}},
	"health.PlatformAll":                              {[]string{"verb:verify"}, []string{"cmd/swhurl-v2.cli.verifyPlatform"}},
	"health/rules.BackupJobLocation":                  {[]string{"verb:verify"}, nil},
	"health/rules.ClickStackPod":                      {[]string{"verb:verify"}, nil},
	"health/rules.ClickStackSelector":                 {[]string{"verb:verify"}, nil},
	"health/rules.CompareIngestion":                   {[]string{"verb:verify"}, nil},
	"health/rules.CompiledInstance.Namespace":         {[]string{"verb:verify"}, nil},
	"health/rules.CompiledObject":                     {[]string{"verb:verify"}, []string{"cmd/swhurl-v2.cli.compiledInstance"}},
	"health/rules.DecodeFluxSettings":                 {[]string{"verb:verify"}, nil},
	"health/rules.EncodePlatformReport":               {[]string{"verb:verify"}, []string{"cmd/swhurl-v2.cli.verify"}},
	"health/rules.EventNamespaces":                    {[]string{"verb:verify"}, nil},
	"health/rules.FluxSettings.Controllers":           {[]string{"verb:verify"}, nil},
	"health/rules.GitHubRepository":                   {[]string{"verb:verify"}, []string{"adapters/github.API.AppFile", "adapters/github.validate", "adapters/github/githubtest.Fake.read"}},
	"health/rules.ImagePolicies":                      {[]string{"verb:verify"}, nil},
	"health/rules.ImagePolicy.Ready":                  {[]string{"verb:verify"}, nil},
	"health/rules.InstalledRepository":                {[]string{"verb:verify"}, nil},
	"health/rules.MergeFailures":                      {[]string{"verb:verify"}, nil},
	"health/rules.MongoVolumeName":                    {[]string{"verb:verify"}, nil},
	"health/rules.ParseRegistration":                  {[]string{"verb:verify"}, nil},
	"health/rules.PlatformChecks":                     {[]string{"verb:verify"}, nil},
	"health/rules.PlatformReport.Passed":              {[]string{"verb:verify"}, []string{"cmd/swhurl-v2.cli.verify"}},
	"health/rules.PlatformScopeChecks":                {[]string{"verb:verify"}, nil},
	"health/rules.PlatformText":                       {[]string{"verb:verify"}, []string{"cmd/swhurl-v2.cli.verify"}},
	"health/rules.SystemLogTTL":                       {[]string{"verb:verify"}, nil},
	"health/rules.TelemetryTTL":                       {[]string{"verb:verify"}, nil},
	"health/rules.WebhookHost":                        {[]string{"verb:verify"}, nil},
	"notifications.CheckNotifications":                {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.cli.notificationsCheck"}},
	"notifications.NewNotifier":                       {[]string{"verb:notify-serve"}, []string{"cmd/swhurl-v2.newNotifyService"}},
	"notifications.NotificationsHeartbeat":            {[]string{"verb:notifications-heartbeat"}, []string{"cmd/swhurl-v2.cli.notificationsHeartbeat"}},
	"notifications.Notifier.AcceptAlert":              {[]string{"verb:notify-serve"}, []string{"cmd/swhurl-v2.notifyService.handler"}},
	"notifications.Notifier.AcceptMessage":            {[]string{"verb:notify-serve"}, []string{"cmd/swhurl-v2.notifyService.handler"}},
	"notifications.Notifier.Deliver":                  {[]string{"verb:notify-serve"}, []string{"cmd/swhurl-v2.notifyService.pass"}},
	"notifications/rules/heartbeat.Decide":            {[]string{"verb:notifications-heartbeat"}, nil},
	"notifications/rules/heartbeat.Decision.Notice":   {[]string{"verb:notifications-heartbeat"}, nil},
	"notifications/rules/heartbeat.DecodeState":       {[]string{"verb:notifications-heartbeat"}, nil},
	"notifications/rules/heartbeat.Job.Key":           {[]string{"verb:notifications-heartbeat"}, nil},
	"notifications/rules/heartbeat.State.Encode":      {[]string{"verb:notifications-heartbeat"}, nil},
	"notifications/rules/heartbeat.Watched":           {[]string{"verb:notifications-heartbeat"}, []string{"cmd/swhurl-v2.heartbeatJobs"}},
	"notifications/rules/incident.DecodeState":        {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.Entry.About":        {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.logChecker"}},
	"notifications/rules/incident.Entry.Click":        {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.Entry.Key":          {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.Entry.Message":      {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.Entry.Priority":     {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.logChecker"}},
	"notifications/rules/incident.Entry.Title":        {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.logChecker"}},
	"notifications/rules/incident.Evaluate":           {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.State.CopyHealth":   {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.State.Encode":       {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.State.Held":         {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.logChecker"}},
	"notifications/rules/incident.State.Instances":    {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.cli.notificationsCheck"}},
	"notifications/rules/incident.State.Pending":      {[]string{"verb:notifications-check"}, []string{"cmd/swhurl-v2.cli.notificationsCheck", "cmd/swhurl-v2.logChecker"}},
	"notifications/rules/incident.State.Settle":       {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/incident.Unknown":            {[]string{"verb:notifications-check"}, nil},
	"notifications/rules/notify.Alert.Request":        {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Alert.Signed":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Bearer":               {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.ChannelOf":            {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.CheckBody":            {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.DecodeAlert":          {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.DecodeMessage":        {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.DecodeRoutes":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.DecodeState":          {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Entry.Publication":    {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Identity":             {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Instance.Namespace":   {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Named":                {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.OfNamespace":          {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Publication.Document": {[]string{"verb:notify-serve"}, []string{"adapters/ntfy.Topics.Publish", "adapters/ntfy/ntfytest.Contract", "adapters/ntfy/ntfytest.Fake.Publish"}},
	"notifications/rules/notify.RateLimit.Take":       {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Refusal.Error":        {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Routes.Channels":      {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Sender.IsApp":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.SenderOf":             {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.State.Accept":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.State.Encode":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.State.Expire":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.State.Requeue":        {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.State.Settle":         {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.State.Take":           {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.TeamOf":               {[]string{"verb:notify-serve"}, nil},
	"notifications/rules/notify.Unavailable":          {[]string{"verb:notify-serve"}, nil},
	"orchestration.AcquireChart":                      {[]string{"verb:records chart"}, []string{"cmd/swhurl-v2.cli.acquireChart"}},
	"orchestration.AppHooks":                          {[]string{"verb:app-hooks"}, []string{"cmd/swhurl-v2.cli.appHooks"}},
	"orchestration.AppRepo":                           {[]string{"verb:app-repo"}, []string{"cmd/swhurl-v2.cli.createAppRepo"}},
	"orchestration.PrepareAppTemplate":                {[]string{"verb:app-repo", "verb:app-template prepare"}, []string{"cmd/swhurl-v2.cli.prepareAppTemplate"}},
	"orchestration.AppTemplateTest":                   {[]string{"verb:app-template-test"}, []string{"cmd/swhurl-v2.cli.appTemplateTest"}},
	"orchestration.BootstrapClickStack":               {[]string{"verb:clickstack-bootstrap"}, []string{"cmd/swhurl-v2.cli.clickstackBootstrap"}},
	"orchestration.ChangeRegistry":                    {[]string{"operation:team-add", "operation:team-edit", "operation:team-remove", "operation:team-channel-set", "operation:team-channel-remove"}, nil},
	"orchestration.ChangeRegistryIn":                  {[]string{"operation:team-add", "operation:team-edit", "operation:team-remove", "operation:team-channel-set", "operation:team-channel-remove"}, []string{"cmd/swhurl-v2.cli.runTeam", "cmd/swhurl-v2.cli.team"}},
	"orchestration.ChannelRemoveDeclaration":          {[]string{"operation:team-channel-remove"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"orchestration.ChannelSetDeclaration":             {[]string{"operation:team-channel-set"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"orchestration.CheckPolicy":                       {[]string{"verb:records policy"}, []string{"cmd/swhurl-v2.cli.policy"}},
	"orchestration.CheckRepo":                         {[]string{"verb:check-repo"}, []string{"cmd/swhurl-v2.cli.checkRepo"}},
	"orchestration.CheckSecrets":                      {[]string{"verb:check-secrets"}, []string{"cmd/swhurl-v2.cli.checkSecrets"}},
	"orchestration.CheckWorkstreams":                  {[]string{"verb:workstreams"}, []string{"cmd/swhurl-v2.cli.workstreams"}},
	"orchestration.ClearFlag":                         {[]string{"verb:app flag clear"}, []string{"cmd/swhurl-v2.cli.flags"}},
	"orchestration.ClickStackRunners":                 {[]string{"verb:clickstack-bootstrap", "verb:clickstack-dashboards"}, []string{"cmd/swhurl-v2.bootstrapPorts", "cmd/swhurl-v2.dashboardPorts"}},
	"orchestration.DecodeOrdered":                     {[]string{"verb:console"}, nil},
	"orchestration.DestroyData":                       {[]string{"verb:destroy-data"}, []string{"cmd/swhurl-v2.cli.destroyData"}},
	"orchestration.FlagAudit":                         {[]string{"verb:app flag set", "verb:app flag clear"}, []string{"cmd/swhurl-v2.cli.flags"}},
	"orchestration.FlagDeclaration":                   {[]string{"verb:app flag set", "verb:app flag clear"}, []string{"cmd/swhurl-v2.cli.flags"}},
	"orchestration.Flags":                             {[]string{"verb:app flag set", "verb:app flag clear"}, []string{"cmd/swhurl-v2.cli.flags"}},
	"orchestration.Flux":                              {[]string{"verb:unit"}, []string{"cmd/swhurl-v2.cli.unit"}},
	"orchestration.ImageDeclaration":                  {[]string{"verb:image-declaration"}, []string{"cmd/swhurl-v2.cli.imageDeclaration"}},
	"orchestration.LifecycleTest":                     {[]string{"verb:lifecycle-test"}, []string{"cmd/swhurl-v2.cli.lifecycleTest"}},
	"orchestration.Mint":                              {[]string{"verb:mint"}, []string{"cmd/swhurl-v2.cli.mint"}},
	"orchestration.OrderedValue.Member":               {[]string{"verb:console"}, nil},
	"orchestration.OrderedValue.Text":                 {[]string{"verb:console"}, nil},
	"orchestration.Refusal.Error":                     {[]string{"verb:console", "verb:app flag set", "verb:app flag clear", "verb:unit", "verb:destroy-data"}, nil},
	"orchestration.RegistryOutcome.Summary":           {[]string{"operation:team-add", "operation:team-edit", "operation:team-remove", "operation:team-channel-set", "operation:team-channel-remove"}, []string{"cmd/swhurl-v2.cli.runTeam", "cmd/swhurl-v2.cli.team"}},
	"orchestration.RenderPath":                        {[]string{"verb:records render"}, []string{"cmd/swhurl-v2.cli.renderPath"}},
	"orchestration.ScalarText":                        {[]string{"verb:console"}, nil},
	"orchestration.SetCertIssuer":                     {[]string{"verb:platform-certs"}, []string{"cmd/swhurl-v2.cli.platformCerts"}},
	"orchestration.SetFlag":                           {[]string{"verb:app flag set"}, []string{"cmd/swhurl-v2.cli.flags"}},
	"orchestration.SyncDashboards":                    {[]string{"verb:clickstack-dashboards"}, []string{"cmd/swhurl-v2.cli.clickstackDashboards"}},
	"orchestration.TeamAddDeclaration":                {[]string{"operation:team-add"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"orchestration.TeamEditDeclaration":               {[]string{"operation:team-edit"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"orchestration.TeamRemoveDeclaration":             {[]string{"operation:team-remove"}, []string{"cmd/swhurl-v2.var(kindOperations)"}},
	"orchestration.TeamScenario":                      {[]string{"verb:team-scenario"}, []string{"cmd/swhurl-v2.cli.teamScenario"}},
	"orchestration.UnreachableFlags":                  {[]string{"verb:app flag set", "verb:app flag clear"}, nil},
	"provisioning.CheckRender":                        {[]string{"verb:records render"}, []string{"cmd/swhurl-v2.cli.checkRendered"}},
	"provisioning.Checked.Summary":                    {[]string{"verb:records compile", "verb:records render"}, []string{"cmd/swhurl-v2.cli.checkRendered"}},
	"provisioning.CompileInto":                        {[]string{"verb:records compile"}, []string{"cmd/swhurl-v2.cli.compile"}},
	"provisioning.Complete":                           {[]string{"verb:records compile"}, nil},
	"provisioning.DecideTree":                         {[]string{"verb:records policy"}, []string{"cmd/swhurl-v2.cli.policy"}},
	"provisioning.EncryptedSeed":                      {[]string{"verb:mint"}, nil},
	"provisioning.InstanceDocuments":                  {[]string{"verb:records compile"}, nil},
	"provisioning.RecordFiles":                        {[]string{"verb:records compile"}, nil},
	"provisioning.Refusal.Error":                      {[]string{"verb:records compile", "verb:records render"}, nil},
	"provisioning.Render":                             {[]string{"verb:records render"}, []string{"cmd/swhurl-v2.cli.render", "cmd/swhurl-v2.cli.runStep"}},
	"provisioning.Rendered.Summary":                   {[]string{"verb:records compile", "verb:records render"}, []string{"cmd/swhurl-v2.cli.render", "cmd/swhurl-v2.cli.runStep"}},
	"provisioning.WriteCompiled":                      {[]string{"verb:records compile"}, nil},
	"provisioning/rules.CommitRevision":               {[]string{"verb:records compile", "verb:records render"}, []string{"cmd/swhurl-v2.cli.renderRevision"}},
	"provisioning/rules.Compile":                      {[]string{"verb:records compile", "verb:records render"}, []string{"cmd/swhurl-v2.cli.compile"}},
	"provisioning/rules.Declare":                      {[]string{"verb:records compile", "verb:records render"}, nil},
	"provisioning/rules.Documents":                    {[]string{"verb:records compile", "verb:records render"}, nil},
	"provisioning/rules.FolderHolds":                  {[]string{"verb:status"}, []string{"cmd/swhurl-v2.cli.describeRecords"}},
	"provisioning/rules.RecordedRevision":             {[]string{"verb:records compile", "verb:records render"}, nil},
	"provisioning/rules.RenderTree":                   {[]string{"verb:records compile", "verb:records render"}, nil},
	"provisioning/rules.Tree.Documents":               {[]string{"verb:records compile", "verb:records render"}, nil},
	"recovery.Prepare":                                {[]string{"verb:restore"}, []string{"cmd/swhurl-v2.cli.prepareRestore"}},
	"recovery.Prepared.Confirm":                       {[]string{"verb:restore"}, []string{"cmd/swhurl-v2.cli.performRestore"}},
	"recovery.Refusal.Error":                          {[]string{"verb:restore"}, nil},
	"recovery.Restore":                                {[]string{"verb:restore"}, []string{"cmd/swhurl-v2.cli.performRestore"}},
	"recovery/rules.ArchiveMetadataOf":                {[]string{"verb:restore"}, nil},
	"recovery/rules.BackupLocation":                   {[]string{"verb:restore"}, nil},
	"recovery/rules.Error.Error":                      {[]string{"verb:restore"}, nil},
	"recovery/rules.InstanceArchive":                  {[]string{"verb:restore"}, nil},
	"recovery/rules.InstanceArchiveQuery":             {[]string{"verb:restore"}, []string{"cmd/swhurl-v2.cli.instanceArchives"}},
	"recovery/rules.MetadataKey":                      {[]string{"verb:restore"}, nil},
	"recovery/rules.NewestArchive":                    {[]string{"verb:restore"}, nil},
	"recovery/rules.RestoreOf":                        {[]string{"verb:restore"}, nil},
	"recovery/rules.RestorePlan.Ready":                {[]string{"verb:restore"}, nil},
	"recovery/rules.SelectArchive":                    {[]string{"verb:restore"}, nil},
	"recovery/rules.ValidateReadURLTTL":               {[]string{"verb:restore"}, []string{"cmd/swhurl-v2.cli.presignedRead"}},
}

func TestDeclaredSteps(t *testing.T) {
	m := module(t)
	exports, err := stepExports(m)
	if err != nil {
		t.Fatal(err)
	}
	known, err := stepResolutions(m)
	if err != nil {
		t.Fatal(err)
	}
	report(t, checkDeclaredSteps(m, Steps, known, exports))
}

// stepResolutions reads the actual publication sources rather than maintaining another verb
// or declaration list. Declarations is the same fresh list that api --json publishes.
func stepResolutions(m *Module) (map[string]bool, error) {
	known := map[string]bool{}
	command := m.Packages["cmd/swhurl-v2"]
	console := m.Packages["console"]
	if command == nil || console == nil {
		return nil, fmt.Errorf("cannot resolve API publication sources")
	}
	for _, file := range command.Source() {
		for _, decl := range file.AST.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok || len(value.Names) != 1 || value.Names[0].Name != "apiOperations" {
					continue
				}
				if len(value.Values) != 1 {
					return nil, fmt.Errorf("%s: unsupported apiOperations initializer", stepPosition(m, value.Pos()))
				}
				list, ok := value.Values[0].(*ast.CompositeLit)
				if !ok {
					return nil, fmt.Errorf("unsupported apiOperations list")
				}
				for _, entry := range list.Elts {
					operation, ok := entry.(*ast.CompositeLit)
					if !ok || len(operation.Elts) != 3 {
						return nil, fmt.Errorf("unsupported apiOperations entry")
					}
					id, ok := stepString(operation.Elts[0])
					if !ok {
						return nil, fmt.Errorf("nonliteral classified verb")
					}
					known["verb:"+id] = true
				}
			}
		}
	}
	for _, file := range console.Source() {
		for _, decl := range file.AST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != "Declarations" {
				continue
			}
			expression, err := stepReturned(fn)
			if err != nil {
				return nil, err
			}
			list, ok := expression.(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("Declarations must return a literal list")
			}
			names := imported(file)
			for _, entry := range list.Elts {
				call, ok := entry.(*ast.CallExpr)
				if !ok || len(call.Args) != 0 {
					return nil, fmt.Errorf("unsupported published declaration entry")
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return nil, fmt.Errorf("unsupported declaration constructor")
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok {
					return nil, fmt.Errorf("unsupported declaration owner")
				}
				dir := m.local(names[pkg.Name])
				owner := m.Packages[dir]
				if owner == nil {
					return nil, fmt.Errorf("missing declaration owner %s", dir)
				}
				found := false
				for _, source := range owner.Source() {
					for _, d := range source.AST.Decls {
						declaration, ok := d.(*ast.FuncDecl)
						if !ok || declaration.Recv != nil || declaration.Name.Name != sel.Sel.Name {
							continue
						}
						id, err := stepDeclarationID(declaration, owner)
						if err != nil {
							return nil, fmt.Errorf("%s: %w", stepPosition(m, declaration.Pos()), err)
						}
						known["operation:"+id] = true
						found = true
					}
				}
				if !found {
					return nil, fmt.Errorf("missing declaration constructor %s.%s", dir, sel.Sel.Name)
				}
			}
		}
	}
	if len(known) == 0 {
		return nil, fmt.Errorf("empty API publication")
	}
	return known, nil
}

// Only the actual returned expression supplies publication data. Calls whose result is
// discarded, nested ID fields, and unsupported constructor forms cannot grant permission.
func stepReturned(fn *ast.FuncDecl) (ast.Expr, error) {
	if fn.Body == nil {
		return nil, fmt.Errorf("%s has no body", fn.Name.Name)
	}
	var result ast.Expr
	var direct *ast.ReturnStmt
	for _, statement := range fn.Body.List {
		if ret, ok := statement.(*ast.ReturnStmt); ok {
			if result != nil || len(ret.Results) != 1 {
				return nil, fmt.Errorf("unsupported return in %s", fn.Name.Name)
			}
			result = ret.Results[0]
			direct = ret
		}
	}
	if result == nil {
		return nil, fmt.Errorf("no direct return in %s", fn.Name.Name)
	}
	nested := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if ret, ok := n.(*ast.ReturnStmt); ok && ret != direct {
			nested = true
		}
		return true
	})
	if nested {
		return nil, fmt.Errorf("unsupported nested return in %s", fn.Name.Name)
	}
	return result, nil
}

func stepDeclarationID(fn *ast.FuncDecl, owner *Package) (string, error) {
	expression, err := stepReturned(fn)
	if err != nil {
		return "", err
	}
	if literal, ok := expression.(*ast.CompositeLit); ok {
		if render(token.NewFileSet(), literal.Type) != "operations.Declaration" {
			return "", fmt.Errorf("unsupported declaration literal")
		}
		for _, entry := range literal.Elts {
			if pair, ok := entry.(*ast.KeyValueExpr); ok {
				if key, ok := pair.Key.(*ast.Ident); ok && key.Name == "ID" {
					if id, ok := stepString(pair.Value); ok {
						return id, nil
					}
				}
			}
		}
	}
	// The registry's shared constructor takes the ID as its first argument and returns it
	// unchanged as the declaration's ID. Verify that shape rather than accepting any call.
	if call, ok := expression.(*ast.CallExpr); ok && len(call.Args) > 0 {
		helper, ok := call.Fun.(*ast.Ident)
		if !ok {
			return "", fmt.Errorf("unsupported declaration helper")
		}
		id, ok := stepString(call.Args[0])
		if !ok {
			return "", fmt.Errorf("nonliteral declaration ID")
		}
		for _, file := range owner.Source() {
			for _, decl := range file.AST.Decls {
				constructor, ok := decl.(*ast.FuncDecl)
				if !ok || constructor.Name.Name != helper.Name || constructor.Recv != nil || len(constructor.Type.Params.List) == 0 {
					continue
				}
				if constructor.Body == nil || len(constructor.Body.List) != 1 {
					return "", fmt.Errorf("declaration helper %s must be a single return", constructor.Name.Name)
				}
				first := constructor.Type.Params.List[0]
				if len(first.Names) != 1 {
					return "", fmt.Errorf("unsupported ID parameter")
				}
				returned, err := stepReturned(constructor)
				if err != nil {
					return "", err
				}
				literal, ok := returned.(*ast.CompositeLit)
				if !ok || render(token.NewFileSet(), literal.Type) != "operations.Declaration" {
					continue
				}
				for _, entry := range literal.Elts {
					pair, ok := entry.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := pair.Key.(*ast.Ident)
					if !ok || key.Name != "ID" {
						continue
					}
					value, ok := pair.Value.(*ast.Ident)
					if ok && value.Name == first.Names[0].Name {
						return id, nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("cannot resolve returned declaration ID in %s", fn.Name.Name)
}

func stepString(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

func checkDeclaredSteps(m *Module, steps map[string]Step, known map[string]bool, exports map[string]string) []Violation {
	var found []Violation
	functions := capabilityFunctions(m)
	missing := func(pos token.Pos, what string) {
		found = append(found, Violation{"declared-steps", stepPosition(m, pos), what})
	}
	targets := make([]string, 0, len(functions))
	for target := range functions {
		targets = append(targets, target)
	}
	slices.Sort(targets)
	for _, target := range targets {
		binding, ok := steps[target]
		if !ok || len(binding.Resolutions) == 0 {
			missing(functions[target], target+": exported capability entry point has no declaration or classified verb in Steps")
		}
	}
	used, unresolved := stepTypes(m, exports)
	found = append(found, unresolved...)
	references := make([]string, 0, len(used))
	for target := range used {
		references = append(references, target)
	}
	slices.Sort(references)
	for _, target := range references {
		callers := make([]string, 0, len(used[target]))
		for caller := range used[target] {
			callers = append(callers, caller)
		}
		slices.Sort(callers)
		for _, caller := range callers {
			binding := steps[target]
			reason := ""
			if len(binding.Resolutions) == 0 {
				reason = "no declaration or classified verb"
			} else if !slices.Contains(binding.Callers, caller) {
				reason = "caller has no declared step binding"
			}
			for _, resolution := range binding.Resolutions {
				if !known[resolution] {
					reason = "unknown declaration or classified verb " + resolution
				}
			}
			if reason != "" {
				missing(used[target][caller], fmt.Sprintf("%s references %s: %s", caller, target, reason))
			}
		}
	}
	keys := make([]string, 0, len(steps))
	for target := range steps {
		keys = append(keys, target)
	}
	slices.Sort(keys)
	for _, target := range keys {
		binding := steps[target]
		if functions[target] == token.NoPos {
			found = append(found, Violation{"declared-steps", "archtest/steps_test.go", "Steps names missing capability function " + target})
			continue
		}
		for _, resolution := range binding.Resolutions {
			if !known[resolution] {
				missing(functions[target], target+": unknown declaration or classified verb "+resolution)
			}
		}
		for _, caller := range binding.Callers {
			if used[target][caller] == token.NoPos {
				missing(functions[target], target+": stale Steps caller "+caller)
			}
		}
	}
	return found
}
