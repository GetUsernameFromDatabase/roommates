# Graph Report - roommates  (2026-12-05)

## Corpus Check
- 374 files · ~440,072 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 74 file(s) not represented in the graph (top: .templ 54, (none) 9, .css 5)

## Summary
- 4518 nodes · 19888 edges · 214 communities (165 shown, 49 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 1372 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `586f6767`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- handlers.go
- CN
- en
- et
- alertdialog_templ.go
- github.com/jackc/pgx/v5/pgtype.Date
- vars
- migrations.go
- LKMessage
- T
- time.Time
- components.json
- block-secret-files.sh
- go
- context.Context
- expenses
- household
- household
- permissions
- linters
- Roommates
- dialog.js
- github.com/jackc/pgx/v5/pgtype.UUID
- db/README.md
- handlers/README.md
- services/README.md
- dev-run.sh
- format.sh
- lint.sh
- tools/README.md
- tooltip.js
- components/README.md
- renderer/README.md
- Roommates
- .claude/CLAUDE.md
- roommates
- expenses
- shopping
- shopping
- newEmailToken
- emoji
- emoji
- FromGinContext
- Cursor
- appShell
- notes
- newRouteTest
- select.js
- floating_ui_dom.js
- environment
- files
- inputgroup_templ.go
- CN
- notes
- emoji.js
- GetLocaleString
- github.com/a-h/templ.Component
- choreTestHousehold
- newRouteTest
- use_hover.js
- NewHouseholdMember
- appearance
- app
- advanceRecurring
- files
- Membership
- noRowsAs
- Message
- calendar.js
- environment
- nav
- nav
- FileTarget
- services
- db
- queries/README.md
- data-export
- ErrorCode
- environment
- context
- healthcheck
- ListExportExpensesRow
- vendor-assets.go
- images.go
- export
- floating_ui_core.js
- data-export
- DBTX
- tabbable.js
- useDismiss
- avatar
- sessions.go
- github.com/gin-gonic/gin.Context
- Subscription
- options
- RenderTemplStatus
- chat
- chat
- use_transition_status.js
- confirm-email
- cloudflared
- composite.js
- login-page
- radiogroup.js
- portal.js
- useFocus
- push
- push
- chat-keyboard.js
- mailer.go
- tasks
- export
- HTMLTemplRenderer
- InternalError
- RecurringRow
- switch.js
- mounted
- scroll_lock.js
- account
- .renderEvent
- loadFlat
- account
- TestEventScopes
- invite-page
- common
- popover.js
- mail
- .GetPaymentDetails
- avatar.js
- TestNotifyRecurringDue
- avatar
- tailwind
- ListActiveMembersRow
- registration-page
- floating_focus_manager.js
- LockChoreParams
- common
- useListNavigation
- server
- restart-signal
- dev
- Browser check
- backup.sh
- ListBuyAgainRow
- isRoutesSel
- home-page
- expense-split.js
- checkbox.js
- rewriteImagePlaceholders
- T
- pushPreview
- useClick
- invite-page
- registration-page
- mark_others.js
- mail
- useTypeahead
- count
- internal_backdrop.js
- date-picker.js
- payment
- count
- scripts-watch
- DefaultService
- TestValidReaction
- popover_templ.go
- tailwind-version
- seed
- playwright
- payment
- membershipFromContext
- deleted-with-keep
- deleted-with
- deleted-with-keep
- deleted-with
- restart-watch
- FieldError
- build
- jump-nav.js
- lastTopLevelColon
- .UpdateNote
- home-page
- .writeHouseholdExport
- fmt
- lint
- test
- AccountDeleteBlocked
- update.sh
- confirm-email
- app-key.sh
- .choreTurnAction

## God Nodes (most connected - your core abstractions)
1. `T()` - 181 edges
2. `Membership` - 114 edges
3. `CN()` - 108 edges
4. `T()` - 102 edges
5. `membershipFromContext()` - 93 edges
6. `newTestService()` - 92 edges
7. `expenses` - 76 edges
8. `expenses` - 76 edges
9. `newTestHousehold()` - 73 edges
10. `InternalError()` - 71 edges

## Surprising Connections (you probably didn't know these)
- `HTMX actions` --references--> `Redirect()`  [INFERRED]
  .claude/skills/browser-check/SKILL.md → app/internal/handlers/handlers.go
- `main()` --calls--> `InitLogger()`  [EXTRACTED]
  app/cmd/server/main.go → app/internal/logger/logger.go
- `newRouteTest()` --calls--> `initRoutes()`  [INFERRED]
  app/cmd/server/routes-household_test.go → app/cmd/server/routes.go
- `eventFromContext()` --calls--> `RenderTemplStatus()`  [INFERRED]
  app/internal/handlers/handlers-calendar.go → app/internal/handlers/handlers.go
- `eventFromContext()` --calls--> `swapMainOnError()`  [INFERRED]
  app/internal/handlers/handlers-calendar.go → app/internal/handlers/handlers.go

## Import Cycles
- None detected.

## Communities (214 total, 49 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.06
Nodes (88): TestEmptyEnvIsUnset(), TestSetAppearance(), TestSetLanguage(), TestSafeNextPath(), TestNoteSaveError(), TestJSSource(), TestURL(), wantBlocked() (+80 more)

### Community 1 - "handlers.go"
Cohesion: 0.17
Nodes (9): membershipKey, ctxKey, ctxKey, Props, appearanceKey, directionKey, householdsKey, pendingSettlementsKey (+1 more)

### Community 2 - "CN"
Cohesion: 0.04
Nodes (77): CN(), flattenClasses(), MergeAttributes(), RandomID(), twMapTokens(), twReorder(), Action(), Description() (+69 more)

### Community 3 - "en"
Cohesion: 0.05
Nodes (38): title, en, app, email, email-placeholder, language, login-page, logout (+30 more)

### Community 4 - "et"
Cohesion: 0.05
Nodes (39): title, mode, mode-dark, mode-light, mode-system, theme, theme-home, theme-plain (+31 more)

### Community 5 - "alertdialog_templ.go"
Cohesion: 0.12
Nodes (32): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, MediaProps, OverlayProps (+24 more)

### Community 6 - "github.com/jackc/pgx/v5/pgtype.Date"
Cohesion: 0.03
Nodes (83): GetHouseholdRow, Event, newEventInput(), canChangeEvent(), checkOccurrence(), clockOf(), copyEvent(), DateOnly() (+75 more)

### Community 7 - "vars"
Cohesion: 0.20
Nodes (9): use_gitignore, vars, PORT, TAILWIND_INPUT, TAILWIND_OUTPUT, TAILWIND_VERSION, VERSION, version (+1 more)

### Community 8 - "migrations.go"
Cohesion: 0.19
Nodes (12): ensureMigrationRow(), ensureMigrationTable(), getMigrationVersion(), MigrateToLatest(), NewMigrations(), SelectMigrationVersion(), TestMigrateToLatestConcurrently(), TestMigrateUpAndDown() (+4 more)

### Community 9 - "LKMessage"
Cohesion: 0.07
Nodes (23): LKMessage, TestChangePasswordIsValid(), TestChangeUsernameIsValid(), validateCurrentPassword(), EmailForm, ResetPassword, Household, IsModelValid() (+15 more)

### Community 10 - "T"
Cohesion: 0.10
Nodes (55): DataExportStatus, HouseholdOverview, PurgeDate(), Title(), Button(), T(), ValidationErrors(), Field() (+47 more)

### Community 11 - "time.Time"
Cohesion: 0.09
Nodes (46): CalendarItem, Calendar(), dateAttr(), isoDate(), matcherJSON(), modifiersJSON(), selectedJSON(), toJSON() (+38 more)

### Community 12 - "components.json"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 13 - "block-secret-files.sh"
Cohesion: 0.60
Nodes (3): block(), deny(), block-secret-files.sh script

### Community 14 - "go"
Cohesion: 0.12
Nodes (15): go, emit_enum_valid_method, emit_exact_table_names, emit_json_tags, emit_pointers_for_null_types, out, package, sql_driver (+7 more)

### Community 15 - "context.Context"
Cohesion: 0.01
Nodes (101): ListHouseholdsOfUserRow, timestamptz(), newFakeStore(), Store, New(), Direction(), WithDirection(), GetPendingSettlements() (+93 more)

### Community 16 - "expenses"
Cohesion: 0.03
Nodes (76): expenses, add, amount, amount-locked-currency, amount-locked-left, back, balances, cancel (+68 more)

### Community 17 - "household"
Cohesion: 0.05
Nodes (42): household, back, balance-not-zero, copied, copy-code, copy-link, create-invite, expires (+34 more)

### Community 18 - "household"
Cohesion: 0.05
Nodes (42): household, back, balance-not-zero, copied, copy-code, copy-link, create-invite, expires (+34 more)

### Community 19 - "permissions"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 20 - "linters"
Cohesion: 0.29
Nodes (6): allow-empty, linters, enable, settings, exhaustruct_v5, version

### Community 21 - "Roommates"
Cohesion: 0.05
Nodes (34): Certificates, Generate the certificate, Install mkcert, Assets, Third-party files, Alert, An older dump, Backup (+26 more)

### Community 22 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.UUID"
Cohesion: 0.02
Nodes (106): ListExpenseSharesRow, LockExpenseSharesRow, ListActiveInvitesRow, ListMessagesRow, Chore, RecurringExpense, GetShoppingListRow, ListShoppingListsRow (+98 more)

### Community 27 - "dev-run.sh"
Cohesion: 0.67
Nodes (5): dlv_alive(), dlv_port_busy(), dev-run.sh script, start(), stop()

### Community 31 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 34 - "Roommates"
Cohesion: 0.33
Nodes (5): Commands, Conventions, graphify, Roommates, UI changes

### Community 37 - "expenses"
Cohesion: 0.03
Nodes (76): expenses, add, amount, amount-locked-currency, amount-locked-left, back, balances, cancel (+68 more)

### Community 38 - "shopping"
Cohesion: 0.06
Nodes (36): shopping, add, add-bag-expense, all-bought, back, bought-by, buy-again, buying (+28 more)

### Community 39 - "shopping"
Cohesion: 0.06
Nodes (36): shopping, add, add-bag-expense, all-bought, back, bought-by, buy-again, buying (+28 more)

### Community 40 - "newEmailToken"
Cohesion: 0.09
Nodes (8): GetUserRow, InsertUserParams, LoginRequest, signOutEverywhere(), NormalizeEmail(), TestUserLimit(), newEmailToken(), userLimit

### Community 41 - "emoji"
Cohesion: 0.07
Nodes (30): button, categories-label, category-activities, category-animals, category-custom, category-flags, category-food, category-objects (+22 more)

### Community 42 - "emoji"
Cohesion: 0.07
Nodes (30): button, categories-label, category-activities, category-animals, category-custom, category-flags, category-food, category-objects (+22 more)

### Community 43 - "FromGinContext"
Cohesion: 0.10
Nodes (13): DeleteCookie(), GetCookie(), backTo(), GetHeader(), setLanguageCookie(), safeNextPath(), reload(), Language (+5 more)

### Community 44 - "Cursor"
Cohesion: 0.17
Nodes (7): ListMessageReactionsRow, Chat, ReplyPreview, Cursor, groupReactions(), olderCursor(), ListMessageReactionsParams

### Community 45 - "appShell"
Cohesion: 0.10
Nodes (29): LK, N(), unescapeJSON(), Badge(), badgeClasses(), N(), chatControlLabel(), deleteKeepConfirm() (+21 more)

### Community 46 - "notes"
Cohesion: 0.05
Nodes (42): notes, back, body, body-hint, bold, cancel, delete, delete-confirm (+34 more)

### Community 47 - "newRouteTest"
Cohesion: 0.07
Nodes (28): accountRoutes(), TestLimitBody(), cacheHeaders(), initRoutes(), limitBody(), registerAssets(), TestAssetCaching(), Hub (+20 more)

### Community 48 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 49 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 50 - "environment"
Cohesion: 0.11
Nodes (19): environment, APP_BASE_URL, BACKUP_ALERT_EMAIL, BACKUP_KEEP_DAYS, PGDATABASE, PGHOST, PGPASSWORD, PGUSER (+11 more)

### Community 51 - "files"
Cohesion: 0.05
Nodes (38): files, added-by, all, any-place, any-type, attachments, delete-confirm, delete-keep (+30 more)

### Community 52 - "inputgroup_templ.go"
Cohesion: 0.11
Nodes (23): ActionProps, CancelProps, Size, Type, Variant, Variants(), Props, Addon() (+15 more)

### Community 53 - "CN"
Cohesion: 0.04
Nodes (87): ActionProps, DescriptionProps, TitleProps, DirectionAttributes(), Close(), CloseFor(), Content(), Description() (+79 more)

### Community 54 - "notes"
Cohesion: 0.05
Nodes (42): notes, back, body, body-hint, bold, cancel, delete, delete-confirm (+34 more)

### Community 55 - "emoji.js"
Cohesion: 0.43
Nodes (3): emojiClose(), emojiLoad(), emojiPanel()

### Community 56 - "GetLocaleString"
Cohesion: 0.17
Nodes (11): CategoryName(), balanceRows(), csvAmount(), csvComma(), csvText(), expenseRows(), writeCSV(), FormatSize() (+3 more)

### Community 57 - "github.com/a-h/templ.Component"
Cohesion: 0.06
Nodes (55): Props, Variant, HouseholdSettings, NotificationSetting, Alert(), variantClasses(), Action(), Card() (+47 more)

### Community 58 - "choreTestHousehold"
Cohesion: 0.24
Nodes (17): choreTestHousehold(), everyDayChore(), historyKinds(), mustChore(), mustCreateChore(), rotaOf(), TestChoreFixedRotation(), TestChoreLeastRecent() (+9 more)

### Community 59 - "newRouteTest"
Cohesion: 0.07
Nodes (42): ensureDatabasePool(), main(), newRouteTest(), randomUUID(), send(), TestDeletedHouseholdIsReadOnly(), TestHouseholdRoutesHideFromStrangers(), InitGinEngine() (+34 more)

### Community 60 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 61 - "NewHouseholdMember"
Cohesion: 0.24
Nodes (7): NewHouseholdMember(), notFound(), WithPendingSettlements(), WithUnreadChat(), WithMembership(), New(), Renderer

### Community 62 - "appearance"
Cohesion: 0.25
Nodes (8): mode, mode-dark, mode-light, mode-system, theme, theme-home, theme-plain, appearance

### Community 63 - "app"
Cohesion: 0.12
Nodes (16): dir, flatten, taskfile, cmds, desc, includes, app, cmds (+8 more)

### Community 64 - "advanceRecurring"
Cohesion: 0.12
Nodes (14): InsertExpenseParams, UpdateExpenseParams, logExpenseEdit(), FormatCentsInput(), ExpenseInput, ParseCents(), splitEqual(), TestParseCents() (+6 more)

### Community 65 - "files"
Cohesion: 0.05
Nodes (38): files, added-by, all, any-place, any-type, attachments, delete-confirm, delete-keep (+30 more)

### Community 66 - "Membership"
Cohesion: 0.16
Nodes (9): cleanChore(), firstAssignee(), ChoreInput, ChoreTurn, lockChore(), setChoreRota(), weekdaysOf(), choreMemberPicked() (+1 more)

### Community 67 - "noRowsAs"
Cohesion: 0.05
Nodes (29): Queries, GetExpenseRow, GetInviteByCodeRow, expenseOf(), listName(), logActivity(), logShare(), isUniqueViolation() (+21 more)

### Community 68 - "Message"
Cohesion: 0.39
Nodes (8): Message, MessageFile, Reaction, endsRun(), sameRun(), splitFiles(), startsRun(), TestChatRuns()

### Community 69 - "calendar.js"
Cohesion: 0.09
Nodes (44): addToRange(), build(), calculateFocusTarget(), CalendarDay, calendarFns(), addMonths(), createDateLib(), getISOWeek() (+36 more)

### Community 70 - "environment"
Cohesion: 0.15
Nodes (13): RUSTFS_ACCESS_KEY, RUSTFS_ADDRESS, RUSTFS_CONSOLE_ADDRESS, RUSTFS_CONSOLE_ENABLE, RUSTFS_SECRET_KEY, RUSTFS_VOLUMES, S3_BUCKET, environment (+5 more)

### Community 71 - "nav"
Cohesion: 0.12
Nodes (16): nav, calendar, chat, chores, expenses, files, households-add, label (+8 more)

### Community 72 - "nav"
Cohesion: 0.12
Nodes (16): nav, calendar, chat, chores, expenses, files, households-add, label (+8 more)

### Community 73 - "FileTarget"
Cohesion: 0.09
Nodes (16): ListFilesRow, ListNotesRow, fit(), Thumbnail(), Upload, cleanFileName(), FileMeta, FileTarget (+8 more)

### Community 74 - "services"
Cohesion: 0.18
Nodes (10): ports, profiles, restart, services, mailpit, volumes, db_data, rustfs_data (+2 more)

### Community 75 - "db"
Cohesion: 0.15
Nodes (14): depends_on, ports, restart, stop_grace_period, volumes, depends_on, condition, required (+6 more)

### Community 77 - "data-export"
Cohesion: 0.22
Nodes (9): description, download, new, pending, ready-until, request, requested, title (+1 more)

### Community 79 - "environment"
Cohesion: 0.10
Nodes (22): environment, environment, APP_S3_ACCESS_KEY, APP_S3_SECRET_KEY, DATABASE_HOST, DATABASE_MAX_CONNS, DATABASE_PORT, GIN_MODE (+14 more)

### Community 80 - "context"
Cohesion: 0.27
Nodes (11): build, VERSION, build, args, context, dockerfile, pull, build (+3 more)

### Community 81 - "healthcheck"
Cohesion: 0.29
Nodes (11): healthcheck, command, healthcheck, ports, volumes, interval, retries, test (+3 more)

### Community 82 - "ListExportExpensesRow"
Cohesion: 0.29
Nodes (5): ListExportExpensesRow, ListExportSharesRow, exportFixture(), ListExportExpensesParams, ListExportSharesParams

### Community 83 - "vendor-assets.go"
Cohesion: 0.06
Nodes (36): InitLogger(), flattenYAML(), generateOutputContent(), isPlural(), main(), parseLocaleYml(), pathToConst(), toConstName() (+28 more)

### Community 84 - "images.go"
Cohesion: 0.11
Nodes (15): exifOrientation(), jpegOrientation(), orient(), encodePNG(), jpegWithOrientation(), testImage(), TestOrient(), TestThumbnail() (+7 more)

### Community 85 - "export"
Cohesion: 0.11
Nodes (19): export, balance, balances, category, counterpart, currency, date, expenses-long (+11 more)

### Community 86 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 87 - "data-export"
Cohesion: 0.22
Nodes (9): description, download, new, pending, ready-until, request, requested, title (+1 more)

### Community 89 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 90 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 91 - "avatar"
Cohesion: 0.18
Nodes (11): cancel, choose, crop-hint, description, invalid, remove, remove-confirm, title (+3 more)

### Community 92 - "sessions.go"
Cohesion: 0.29
Nodes (3): gorillaSessionGetter, Session, SessionInfo

### Community 93 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.07
Nodes (4): choreTurnFromForm(), notice(), RenderTempl(), stayInPlace()

### Community 94 - "Subscription"
Cohesion: 0.15
Nodes (8): Message, Pusher, Subscription, TestValidPushSubscription(), validPushSubscription(), Keys, LogPusher, WebPusher

### Community 95 - "options"
Cohesion: 0.22
Nodes (13): logging, logging, restart, volumes, logging, logging, driver, options (+5 more)

### Community 96 - "RenderTemplStatus"
Cohesion: 0.15
Nodes (5): Redirect(), RenderTemplStatus(), ParseCursor(), NotFound(), listForm

### Community 97 - "chat"
Cohesion: 0.09
Nodes (23): attach, cancel-reply, copy, delete-confirm, empty, file-gone, files-too-large, length (+15 more)

### Community 98 - "chat"
Cohesion: 0.09
Nodes (23): attach, cancel-reply, copy, delete-confirm, empty, file-gone, files-too-large, length (+15 more)

### Community 99 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 100 - "confirm-email"
Cohesion: 0.33
Nodes (6): done-description, done-title, invalid-description, taken-description, taken-title, confirm-email

### Community 101 - "cloudflared"
Cohesion: 0.22
Nodes (9): condition, command, depends_on, environment, profiles, restart, app, TUNNEL_TOKEN (+1 more)

### Community 102 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 103 - "login-page"
Cohesion: 0.29
Nodes (7): login-page, create-account, enter-credentials-description, forgot-password, invalid-credentials, no-account, sign-in

### Community 105 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 106 - "portal.js"
Cohesion: 0.39
Nodes (6): containerFor(), createOutsideGuards(), onFocus(), remove(), render(), setFocusManagerState()

### Community 107 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 108 - "push"
Cohesion: 0.17
Nodes (12): push, chat-file, chat-title, confirmed-body, confirmed-title, denied, expense-body, expense-title (+4 more)

### Community 109 - "push"
Cohesion: 0.17
Nodes (12): push, chat-file, chat-title, confirmed-body, confirmed-title, denied, expense-body, expense-title (+4 more)

### Community 111 - "mailer.go"
Cohesion: 0.20
Nodes (8): buildMessage(), Message, isLocalHost(), TestBuildMessage(), TestIsLocalHost(), LogMailer, SMTPMailer, fakeMailer

### Community 112 - "tasks"
Cohesion: 0.22
Nodes (9): desc, tasks, generate, templ, vendor, cmds, desc, cmds (+1 more)

### Community 113 - "export"
Cohesion: 0.11
Nodes (19): export, balance, balances, category, counterpart, currency, date, expenses-long (+11 more)

### Community 115 - "InternalError"
Cohesion: 0.10
Nodes (15): optionalUUID(), settingsPath(), sessionUserID(), hxLocation(), InternalError(), IsRequestHTMX(), stay(), swapMainOnError() (+7 more)

### Community 116 - "RecurringRow"
Cohesion: 0.09
Nodes (18): ListDebtItemsRow, ListExpensesRow, ListPendingSettlementsRow, ListRecurringParams, ListRecurringRow, ListRecurringSharesRow, checkSettled(), Debt (+10 more)

### Community 117 - "switch.js"
Cohesion: 0.31
Nodes (5): forwardClick(), inputOf(), requestCheckedChange(), setup(), sync()

### Community 120 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 123 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 124 - "account"
Cohesion: 0.08
Nodes (25): current-password, delete-blocked-last-owner, delete-blocked-unsettled, delete-confirm, delete-description, delete-submit, delete-title, deleted-description (+17 more)

### Community 125 - ".renderEvent"
Cohesion: 0.21
Nodes (5): calendarDayPath(), eventFormError(), eventFromContext(), eventInputFromForm(), eventOn()

### Community 126 - "loadFlat"
Cohesion: 0.33
Nodes (6): isPlural(), loadFlat(), placeholders(), TestIsPlural(), TestLocalesMatchDefault(), TestPlaceholders()

### Community 127 - "account"
Cohesion: 0.08
Nodes (25): current-password, delete-blocked-last-owner, delete-blocked-unsettled, delete-confirm, delete-description, delete-submit, delete-title, deleted-description (+17 more)

### Community 128 - "TestEventScopes"
Cohesion: 0.22
Nodes (17): loggedKinds(), TestActivityMoney(), wantKinds(), calendarEvents(), dailyEvent(), eventInput(), eventOn(), eventTarget() (+9 more)

### Community 129 - "invite-page"
Cohesion: 0.33
Nodes (6): invite-page, code, description, invalid, join, title

### Community 131 - "common"
Cohesion: 0.20
Nodes (10): cancel, close, delete, former-member, link-invalid, request-failed, save, saved (+2 more)

### Community 134 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 136 - "mail"
Cohesion: 0.12
Nodes (17): mail, account-deleted-body, account-deleted-subject, account-erased-body, account-erased-subject, data-export-body, data-export-subject, email-change-body (+9 more)

### Community 139 - "TestNotifyRecurringDue"
Cohesion: 0.15
Nodes (17): FormatIBAN(), NormalizeIBAN(), TestIBAN(), ValidIBAN(), TestCalendarOverdueRecurring(), TestCopyInputFormOrder(), TestExpenseCleanField(), TestNetDebts() (+9 more)

### Community 141 - "avatar"
Cohesion: 0.18
Nodes (11): cancel, choose, crop-hint, description, invalid, remove, remove-confirm, title (+3 more)

### Community 142 - "tailwind"
Cohesion: 0.33
Nodes (7): preconditions, msg, sh, cmds, desc, preconditions, tailwind

### Community 143 - "ListActiveMembersRow"
Cohesion: 0.09
Nodes (38): ListActiveMembersRow, EventDetail, Checkbox(), initialChecked(), accountOutcome(), eventEdit(), eventFieldError(), eventFields() (+30 more)

### Community 146 - "registration-page"
Cohesion: 0.33
Nodes (6): registration-page, account-exists, already-have-account, description, submit, title

### Community 147 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 149 - "common"
Cohesion: 0.20
Nodes (10): cancel, close, delete, former-member, link-invalid, request-failed, save, saved (+2 more)

### Community 150 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 151 - "server"
Cohesion: 0.29
Nodes (7): SERVER_PORT, SMTP_HOST, cmds, desc, dotenv, env, server

### Community 152 - "restart-signal"
Cohesion: 0.33
Nodes (6): cmds, desc, sources, use_gitignore, exclude, restart-signal

### Community 153 - "dev"
Cohesion: 0.33
Nodes (6): cmds, desc, env, RUSTFS_CONSOLE_ENABLE, SHADCN_TEMPL_DEV, dev

### Community 154 - "Browser check"
Cohesion: 0.18
Nodes (10): Browser check, Check each page, Clean up, Email, HTMX actions, Limits, Report, Selectors (+2 more)

### Community 158 - "home-page"
Cohesion: 0.25
Nodes (8): home-page, create-submit, create-title, greeting, households, join-submit, join-title, no-households

### Community 159 - "expense-split.js"
Cohesion: 0.83
Nodes (3): parseCents(), splitEqual(), update()

### Community 161 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 163 - "T"
Cohesion: 0.06
Nodes (101): ListShoppingItemsRow, choreNextNotice(), readOnly(), ActivityRow, Occurrence, Chore, ChoreDetail, ChoreLogEntry (+93 more)

### Community 165 - "useClick"
Cohesion: 0.39
Nodes (5): useClick(), getNextOpen(), onClick(), onMouseDown(), setOpenWithTouchDelay()

### Community 166 - "invite-page"
Cohesion: 0.33
Nodes (6): invite-page, code, description, invalid, join, title

### Community 167 - "registration-page"
Cohesion: 0.33
Nodes (6): registration-page, account-exists, already-have-account, description, submit, title

### Community 168 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 170 - "mail"
Cohesion: 0.12
Nodes (17): mail, account-deleted-body, account-deleted-subject, account-erased-body, account-erased-subject, data-export-body, data-export-subject, email-change-body (+9 more)

### Community 171 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 173 - "count"
Cohesion: 0.67
Nodes (4): one, other, count, count

### Community 175 - "date-picker.js"
Cohesion: 0.67
Nodes (5): fill(), isoDay(), pad(), setDay(), shownDay()

### Community 179 - "payment"
Cohesion: 0.20
Nodes (10): payment, copy-iban, description, iban, iban-invalid, name, name-invalid, show (+2 more)

### Community 180 - "count"
Cohesion: 0.67
Nodes (4): one, other, count, count

### Community 181 - "scripts-watch"
Cohesion: 0.67
Nodes (3): cmds, desc, scripts-watch

### Community 183 - "DefaultService"
Cohesion: 0.22
Nodes (27): addTestSession(), countRows(), isDeleted(), newTestEmail(), setTestPassword(), TestChangeEmail(), TestChangePassword(), TestDeleteAccountBlocked() (+19 more)

### Community 185 - "popover_templ.go"
Cohesion: 0.16
Nodes (16): Content(), Description(), Header(), state(), Title(), Trigger(), triggerID(), Align (+8 more)

### Community 186 - "tailwind-version"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, tailwind-version

### Community 188 - "seed"
Cohesion: 0.50
Nodes (4): cmds, desc, dotenv, seed

### Community 190 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 192 - "payment"
Cohesion: 0.20
Nodes (10): payment, copy-iban, description, iban, iban-invalid, name, name-invalid, show (+2 more)

### Community 193 - "membershipFromContext"
Cohesion: 0.13
Nodes (5): expenseInputError(), sendCSV(), membershipFromContext(), pageError(), ShoppingItem

### Community 194 - "deleted-with-keep"
Cohesion: 0.67
Nodes (3): one, other, deleted-with-keep

### Community 195 - "deleted-with"
Cohesion: 0.67
Nodes (3): one, other, deleted-with

### Community 196 - "deleted-with-keep"
Cohesion: 0.67
Nodes (3): one, other, deleted-with-keep

### Community 197 - "deleted-with"
Cohesion: 0.67
Nodes (3): one, other, deleted-with

### Community 198 - "restart-watch"
Cohesion: 0.67
Nodes (3): cmds, desc, restart-watch

### Community 204 - "build"
Cohesion: 0.40
Nodes (5): cmds, desc, task, cmds, build

### Community 205 - "jump-nav.js"
Cohesion: 0.70
Nodes (4): line(), queue(), section(), update()

### Community 206 - "lastTopLevelColon"
Cohesion: 0.67
Nodes (3): lastTopLevelColon(), twImportantToV3(), twImportantToV4()

### Community 207 - ".UpdateNote"
Cohesion: 0.27
Nodes (5): noteFromForm(), noteLengthMessage(), noteSaveError(), withNoteImages(), Note

### Community 208 - "home-page"
Cohesion: 0.25
Nodes (8): home-page, create-submit, create-title, greeting, households, join-submit, join-title, no-households

### Community 210 - ".writeHouseholdExport"
Cohesion: 0.18
Nodes (7): WithLocale(), TestZipName(), uniqueZipName(), zipJSON(), zipName(), SplitFileName(), TestSplitFileName()

### Community 211 - "fmt"
Cohesion: 0.67
Nodes (3): cmds, desc, fmt

### Community 213 - "lint"
Cohesion: 0.67
Nodes (3): cmds, desc, lint

### Community 214 - "test"
Cohesion: 0.67
Nodes (3): test, cmds, desc

### Community 216 - "update.sh"
Cohesion: 0.67
Nodes (3): APP_VERSION, confirm(), update.sh script

### Community 218 - "confirm-email"
Cohesion: 0.33
Nodes (6): done-description, done-title, invalid-description, taken-description, taken-title, confirm-email

### Community 221 - "app-key.sh"
Cohesion: 0.90
Nodes (4): admin(), must(), new_secret(), app-key.sh script

### Community 227 - ".choreTurnAction"
Cohesion: 0.25
Nodes (4): choreFormError(), choreFromContext(), choreInput(), choreInputFromForm()

## Knowledge Gaps
- **4 isolated node(s):** `npx`, `@playwright/mcp`, `roommates`, `APP_VERSION`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1340 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **49 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `et` connect `et` to `invite-page`, `common`, `avatar`, `household`, `registration-page`, `expenses`, `shopping`, `emoji`, `mail`, `notes`, `payment`, `files`, `nav`, `home-page`, `data-export`, `chat`, `confirm-email`, `login-page`, `push`, `export`, `account`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **What connects `npx`, `@playwright/mcp`, `roommates` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.06181410974244121 - nodes in this community are weakly interconnected._
- **Why does `T()` connect `T` to `handlers.go`, `CN`, `alertdialog_templ.go`, `github.com/jackc/pgx/v5/pgtype.Date`, `T`, `time.Time`, `context.Context`, `ListActiveMembersRow`, `github.com/jackc/pgx/v5/pgtype.UUID`, `newEmailToken`, `FromGinContext`, `Cursor`, `appShell`, `newRouteTest`, `inputgroup_templ.go`, `CN`, `GetLocaleString`, `github.com/a-h/templ.Component`, `newRouteTest`, `advanceRecurring`, `membershipFromContext`, `Membership`, `noRowsAs`, `.UpdateNote`, `.writeHouseholdExport`, `github.com/gin-gonic/gin.Context`, `RenderTemplStatus`, `.choreTurnAction`, `InternalError`, `.renderEvent`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Should `CN` be split into smaller, more focused modules?**
  _Cohesion score 0.043037974683544304 - nodes in this community are weakly interconnected._
- **Why does `en` connect `en` to `mail`, `expenses`, `household`, `common`, `home-page`, `invite-page`, `registration-page`, `shopping`, `emoji`, `notes`, `files`, `payment`, `appearance`, `nav`, `data-export`, `export`, `confirm-email`, `avatar`, `chat`, `push`, `account`?**
  _High betweenness centrality (0.009) - this node is a cross-community bridge._
- **Should `en` be split into smaller, more focused modules?**
  _Cohesion score 0.05128205128205128 - nodes in this community are weakly interconnected._