# Graph Report - roommates  (2026-12-07)

## Corpus Check
- 382 files · ~457,189 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 74 file(s) not represented in the graph (top: .templ 54, (none) 9, .css 5)

## Summary
- 4654 nodes · 20775 edges · 219 communities (176 shown, 43 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 1457 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `67c26bdd`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- handlers.go
- choreFromContext
- en
- et
- schedulePicker
- github.com/jackc/pgx/v5/pgtype.Date
- vars
- alertdialog_templ.go
- LKMessage
- github.com/a-h/templ.Component
- T
- components.json
- block-secret-files.sh
- go
- context.Context
- expenses
- household
- household
- permissions
- formatters
- README.md
- dialog.js
- generate-locales-keys.go
- .renderEvent
- payment
- .writeHouseholdExport
- dev-run.sh
- format.sh
- lint.sh
- tools/README.md
- tooltip.js
- components/README.md
- LoadLocales
- CN
- .claude/CLAUDE.md
- roommates
- expenses
- shopping
- shopping
- newEmailToken
- emoji
- emoji
- card_templ.go
- logger.go
- .UpdateNote
- notes
- payment
- select.js
- floating_ui_dom.js
- environment
- files
- Set up a server
- vendor-assets_test.go
- notes
- emoji.js
- newRouteTest
- Message
- choreTestHousehold
- migrations.go
- use_hover.js
- generate-locales-languages.go
- Membership
- app
- Queries
- files
- Membership
- RecurringRow
- ListBuyAgainRow
- calendar.js
- environment
- nav
- nav
- rowsAffected
- services
- db
- db/README.md
- data-export
- ErrorCode
- environment
- context
- healthcheck
- InternalError
- vendor-assets.go
- images.go
- export
- floating_ui_core.js
- data-export
- invite-page
- tabbable.js
- useDismiss
- avatar
- sessions.go
- appShell
- .writeHouseholdExport
- options
- ShortUUID
- chat
- chat
- use_transition_status.js
- Chat
- cloudflared
- composite.js
- RenderTemplStatus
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
- .shoppingAction
- registration-page
- switch.js
- mounted
- scroll_lock.js
- account
- initRoutes
- github.com/gin-gonic/gin.Context
- account
- mustCreateEvent
- appearance
- common
- popover.js
- mail
- appearance
- avatar.js
- MemberName
- avatar
- tailwind
- TestDeleteAndRestoreAccount
- registration-page
- floating_focus_manager.js
- ListExportExpensesRow
- common
- useListNavigation
- server
- restart-signal
- dev
- Browser check
- backup.sh
- Variants
- Deploy
- home-page
- expense-split.js
- checkbox.js
- Renderer
- membershipFromContext
- useClick
- github.com/jackc/pgx/v5/pgtype.UUID
- confirm-email
- mark_others.js
- mail
- useTypeahead
- count
- internal_backdrop.js
- date-picker.js
- Redirect
- count
- scripts-watch
- seed
- Event
- lastTopLevelColon
- tailwind-version
- Backup
- seed
- playwright
- TestMain
- deleted-with-keep
- deleted-with
- deleted-with-keep
- deleted-with
- restart-watch
- confirm-email
- Roommates
- Roommates
- FieldError
- build
- jump-nav.js
- invite-page
- loadFlat
- home-page
- fmt
- lint
- test
- AccountDeleteBlocked
- update.sh
- Major upgrade
- testUUID
- app-key.sh
- LockChoreParams
- isRoutesSel
- popover_templ.go

## God Nodes (most connected - your core abstractions)
1. `T()` - 189 edges
2. `Membership` - 120 edges
3. `CN()` - 111 edges
4. `T()` - 104 edges
5. `membershipFromContext()` - 94 edges
6. `newTestService()` - 94 edges
7. `expenses` - 76 edges
8. `expenses` - 76 edges
9. `newTestHousehold()` - 73 edges
10. `InternalError()` - 72 edges

## Surprising Connections (you probably didn't know these)
- `HTMX actions` --references--> `Redirect()`  [INFERRED]
  .claude/skills/browser-check/SKILL.md → app/internal/handlers/handlers.go
- `How migrations run` --references--> `MigrateToLatest()`  [INFERRED]
  app/internal/db/README.md → app/internal/db/migrations.go
- `Tests` --references--> `TestPool()`  [INFERRED]
  app/internal/services/README.md → app/internal/db/testlock.go
- `Helpers in [handlers.go](handlers.go)` --references--> `InternalError()`  [INFERRED]
  app/internal/handlers/README.md → app/internal/handlers/handlers.go
- `Helpers in [handlers.go](handlers.go)` --references--> `RenderTempl()`  [INFERRED]
  app/internal/handlers/README.md → app/internal/handlers/handlers.go

## Import Cycles
- None detected.

## Communities (219 total, 43 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.05
Nodes (99): TestEmptyEnvIsUnset(), TestSetAppearance(), TestChatView(), TestSetLanguage(), TestSafeNextPath(), TestNoteSaveError(), TestJSSource(), TestURL() (+91 more)

### Community 1 - "handlers.go"
Cohesion: 0.17
Nodes (9): membershipKey, ctxKey, ctxKey, Props, appearanceKey, directionKey, householdsKey, pendingSettlementsKey (+1 more)

### Community 2 - "choreFromContext"
Cohesion: 0.20
Nodes (4): choreFormError(), choreFromContext(), choreInputFromForm(), swapMainOnError()

### Community 3 - "en"
Cohesion: 0.05
Nodes (38): title, en, app, email, email-placeholder, language, login-page, logout (+30 more)

### Community 4 - "et"
Cohesion: 0.05
Nodes (38): title, et, app, email, email-placeholder, language, login-page, logout (+30 more)

### Community 5 - "schedulePicker"
Cohesion: 0.39
Nodes (5): scheduleEvery(), schedulePicker(), segmented(), schedulePick, segmentOption

### Community 6 - "github.com/jackc/pgx/v5/pgtype.Date"
Cohesion: 0.03
Nodes (41): ClaimChoreNotifiedParams, ClaimChoreNudgedParams, ClaimEventReminderParams, CountUpcomingEventsParams, DeleteDetachedEventsParams, DeleteEventExceptionsParams, InsertChoreLogParams, InsertChoreParams (+33 more)

### Community 7 - "vars"
Cohesion: 0.20
Nodes (9): use_gitignore, vars, PORT, TAILWIND_INPUT, TAILWIND_OUTPUT, TAILWIND_VERSION, VERSION, version (+1 more)

### Community 8 - "alertdialog_templ.go"
Cohesion: 0.12
Nodes (32): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, MediaProps, OverlayProps (+24 more)

### Community 9 - "LKMessage"
Cohesion: 0.07
Nodes (23): LKMessage, TestChangePasswordIsValid(), TestChangeUsernameIsValid(), validateCurrentPassword(), EmailForm, ResetPassword, Household, IsModelValid() (+15 more)

### Community 10 - "github.com/a-h/templ.Component"
Cohesion: 0.07
Nodes (112): ListActiveMembersRow, GetUserRow, HouseholdOverview, PaymentDetails, Button(), Checkbox(), T(), ValidationErrors() (+104 more)

### Community 11 - "T"
Cohesion: 0.05
Nodes (84): newEventInput(), WithLocale(), readOnly(), ActivityRow, CalendarItem, EventDetail, EventInput, Occurrence (+76 more)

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
Nodes (103): timestamptz(), csvComma(), writeCSV(), newFakeStore(), newInviteCode(), Store, New(), Direction() (+95 more)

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

### Community 20 - "formatters"
Cohesion: 0.07
Nodes (26): paths, rules, allow-empty, formatters, enable, exclusions, settings, ignore-string-values (+18 more)

### Community 21 - "README.md"
Cohesion: 0.22
Nodes (5): Certificates, Generate the certificate, Install mkcert, Assets, Third-party files

### Community 22 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 23 - "generate-locales-keys.go"
Cohesion: 0.23
Nodes (8): flattenYAML(), generateOutputContent(), isPlural(), main(), parseLocaleYml(), pathToConst(), toConstName(), writeOutput()

### Community 24 - ".renderEvent"
Cohesion: 0.22
Nodes (5): calendarDayPath(), eventFormError(), eventFromContext(), eventInputFromForm(), eventOn()

### Community 25 - "payment"
Cohesion: 0.20
Nodes (10): payment, copy-iban, description, iban, iban-invalid, name, name-invalid, show (+2 more)

### Community 26 - ".writeHouseholdExport"
Cohesion: 0.31
Nodes (6): TestZipName(), uniqueZipName(), zipJSON(), zipName(), SplitFileName(), TestSplitFileName()

### Community 27 - "dev-run.sh"
Cohesion: 0.67
Nodes (5): dlv_alive(), dlv_port_busy(), dev-run.sh script, start(), stop()

### Community 31 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 33 - "LoadLocales"
Cohesion: 0.08
Nodes (36): ensureDatabasePool(), main(), InitGinEngine(), CheckPublicEnv(), GetAppBaseURL(), GetDatabaseURL(), GetEnv(), GetSessionKeyPairs() (+28 more)

### Community 34 - "CN"
Cohesion: 0.02
Nodes (170): ActionProps, DescriptionProps, TitleProps, CN(), DirectionAttributes(), flattenClasses(), MergeAttributes(), RandomID() (+162 more)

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
Cohesion: 0.10
Nodes (8): InsertUserParams, LoginRequest, signOutEverywhere(), isUniqueViolation(), NormalizeEmail(), TestUserLimit(), newEmailToken(), userLimit

### Community 41 - "emoji"
Cohesion: 0.07
Nodes (30): button, categories-label, category-activities, category-animals, category-custom, category-flags, category-food, category-objects (+22 more)

### Community 42 - "emoji"
Cohesion: 0.07
Nodes (30): button, categories-label, category-activities, category-animals, category-custom, category-flags, category-food, category-objects (+22 more)

### Community 43 - "card_templ.go"
Cohesion: 0.07
Nodes (42): Props, Variant, choreNextNotice(), Chore, ChoreMember, GetAppearance(), Alert(), variantClasses() (+34 more)

### Community 45 - ".UpdateNote"
Cohesion: 0.27
Nodes (5): noteFromForm(), noteLengthMessage(), noteSaveError(), withNoteImages(), Note

### Community 46 - "notes"
Cohesion: 0.05
Nodes (42): notes, back, body, body-hint, bold, cancel, delete, delete-confirm (+34 more)

### Community 47 - "payment"
Cohesion: 0.20
Nodes (10): payment, copy-iban, description, iban, iban-invalid, name, name-invalid, show (+2 more)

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

### Community 52 - "Set up a server"
Cohesion: 0.20
Nodes (10): 1. Code and .env, 2. Domain on Cloudflare, 3. Tunnel, 4. App address, 5. Web push keys, 6. Email (SMTP), 7. RustFS key for the app, 8. Backups (+2 more)

### Community 53 - "vendor-assets_test.go"
Cohesion: 0.42
Nodes (6): runSync(), fakeNPM(), readFile(), TestCheckAndUpdate(), TestSync(), writeManifest()

### Community 54 - "notes"
Cohesion: 0.05
Nodes (42): notes, back, body, body-hint, bold, cancel, delete, delete-confirm (+34 more)

### Community 55 - "emoji.js"
Cohesion: 0.43
Nodes (5): emojiAboveSheet(), emojiClose(), emojiInsert(), emojiLoad(), emojiPanel()

### Community 56 - "newRouteTest"
Cohesion: 0.10
Nodes (17): TestActivityMoreContinuesOnlyForTheButton(), newRouteTest(), randomUUID(), send(), TestDeletedHouseholdIsReadOnly(), TestHouseholdRoutesHideFromStrangers(), TestActivityExtendsSession(), TestSignOutEverywhereEndsRealSession() (+9 more)

### Community 57 - "Message"
Cohesion: 0.39
Nodes (8): Message, MessageFile, Reaction, endsRun(), sameRun(), splitFiles(), startsRun(), TestChatRuns()

### Community 58 - "choreTestHousehold"
Cohesion: 0.13
Nodes (35): choreTestHousehold(), doneErr(), everyDayChore(), historyKinds(), logErr(), mustChore(), mustCreateChore(), mustLatestLog() (+27 more)

### Community 59 - "migrations.go"
Cohesion: 0.15
Nodes (18): ensureMigrationRow(), ensureMigrationTable(), getMigrationVersion(), MigrateToLatest(), NewMigrations(), SelectMigrationVersion(), TestMigrateToLatestConcurrently(), TestMigrateUpAndDown() (+10 more)

### Community 60 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 61 - "generate-locales-languages.go"
Cohesion: 0.32
Nodes (3): discoverLanguages(), generateLocales(), main()

### Community 62 - "Membership"
Cohesion: 0.07
Nodes (50): ListShoppingItemsRow, logActivity(), checkSettled(), ExpenseFilter, HouseholdSettings, Membership, leaveTx(), ownerActsOnMember() (+42 more)

### Community 63 - "app"
Cohesion: 0.10
Nodes (20): dir, flatten, taskfile, cmds, desc, task, includes, app (+12 more)

### Community 64 - "Queries"
Cohesion: 0.06
Nodes (26): Queries, GetExpenseRow, ListDebtItemsRow, ListExpensesRow, ListPendingSettlementsRow, expenseOf(), logShare(), closeEvenDebts() (+18 more)

### Community 65 - "files"
Cohesion: 0.05
Nodes (38): files, added-by, all, any-place, any-type, attachments, delete-confirm, delete-keep (+30 more)

### Community 66 - "Membership"
Cohesion: 0.10
Nodes (22): Chore, choreInput(), choreRepeats(), choreDoneDays(), choreNextDue(), choreUndoable(), cleanChore(), firstAssignee() (+14 more)

### Community 67 - "RecurringRow"
Cohesion: 0.07
Nodes (24): InsertExpenseParams, UpdateExpenseParams, ListRecurringParams, ListRecurringRow, ListRecurringSharesRow, logExpenseEdit(), FormatCentsInput(), ExpenseInput (+16 more)

### Community 69 - "calendar.js"
Cohesion: 0.08
Nodes (45): addToRange(), build(), calculateFocusTarget(), CalendarDay, calendarFns(), addMonths(), createDateLib(), getISOWeek() (+37 more)

### Community 70 - "environment"
Cohesion: 0.15
Nodes (13): RUSTFS_ACCESS_KEY, RUSTFS_ADDRESS, RUSTFS_CONSOLE_ADDRESS, RUSTFS_CONSOLE_ENABLE, RUSTFS_SECRET_KEY, RUSTFS_VOLUMES, S3_BUCKET, environment (+5 more)

### Community 71 - "nav"
Cohesion: 0.12
Nodes (16): nav, calendar, chat, chores, expenses, files, households-add, label (+8 more)

### Community 72 - "nav"
Cohesion: 0.12
Nodes (16): nav, calendar, chat, chores, expenses, files, households-add, label (+8 more)

### Community 73 - "rowsAffected"
Cohesion: 0.05
Nodes (23): ListFilesRow, GetInviteByCodeRow, FormatIBAN(), NormalizeIBAN(), TestIBAN(), ValidIBAN(), listName(), Upload (+15 more)

### Community 74 - "services"
Cohesion: 0.18
Nodes (10): ports, profiles, restart, services, mailpit, volumes, db_data, rustfs_data (+2 more)

### Community 75 - "db"
Cohesion: 0.15
Nodes (14): depends_on, ports, restart, stop_grace_period, volumes, depends_on, condition, required (+6 more)

### Community 76 - "db/README.md"
Cohesion: 0.40
Nodes (3): Annotations, Parameters, Queries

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

### Community 82 - "InternalError"
Cohesion: 0.23
Nodes (3): sessionUserID(), InternalError(), ParseUUID()

### Community 83 - "vendor-assets.go"
Cohesion: 0.19
Nodes (18): download(), fileSHA256(), latestVersion(), load(), main(), pinLatest(), readJSON(), runCheck() (+10 more)

### Community 84 - "images.go"
Cohesion: 0.13
Nodes (11): exifOrientation(), fit(), jpegOrientation(), orient(), encodePNG(), jpegWithOrientation(), testImage(), TestOrient() (+3 more)

### Community 85 - "export"
Cohesion: 0.11
Nodes (19): export, balance, balances, category, counterpart, currency, date, expenses-long (+11 more)

### Community 86 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 87 - "data-export"
Cohesion: 0.22
Nodes (9): description, download, new, pending, ready-until, request, requested, title (+1 more)

### Community 88 - "invite-page"
Cohesion: 0.33
Nodes (6): invite-page, code, description, invalid, join, title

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

### Community 93 - "appShell"
Cohesion: 0.10
Nodes (31): LK, GetHouseholds(), N(), unescapeJSON(), Badge(), badgeClasses(), N(), chatControlLabel() (+23 more)

### Community 94 - ".writeHouseholdExport"
Cohesion: 0.15
Nodes (8): Message, Pusher, Subscription, TestValidPushSubscription(), validPushSubscription(), Keys, LogPusher, WebPusher

### Community 95 - "options"
Cohesion: 0.22
Nodes (13): logging, logging, restart, volumes, logging, logging, driver, options (+5 more)

### Community 96 - "ShortUUID"
Cohesion: 0.12
Nodes (14): chatView(), optionalUUID(), GetHeader(), ParseShortUUID(), ShortUUID(), URL(), Services, Tests (+6 more)

### Community 97 - "chat"
Cohesion: 0.09
Nodes (23): attach, cancel-reply, copy, delete-confirm, empty, file-gone, files-too-large, length (+15 more)

### Community 98 - "chat"
Cohesion: 0.09
Nodes (23): attach, cancel-reply, copy, delete-confirm, empty, file-gone, files-too-large, length (+15 more)

### Community 99 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 100 - "Chat"
Cohesion: 0.18
Nodes (6): ListMessageReactionsRow, Chat, ReplyPreview, groupReactions(), olderCursor(), ListMessageReactionsParams

### Community 101 - "cloudflared"
Cohesion: 0.22
Nodes (9): condition, command, depends_on, environment, profiles, restart, app, TUNNEL_TOKEN (+1 more)

### Community 102 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 103 - "RenderTemplStatus"
Cohesion: 0.12
Nodes (9): backTo(), safeNextPath(), pageError(), RenderTemplStatus(), stay(), ValidReminderHour(), ShoppingItem, NotFound() (+1 more)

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

### Community 116 - "registration-page"
Cohesion: 0.33
Nodes (6): registration-page, account-exists, already-have-account, description, submit, title

### Community 117 - "switch.js"
Cohesion: 0.31
Nodes (5): forwardClick(), inputOf(), requestCheckedChange(), setup(), sync()

### Community 120 - "mounted"
Cohesion: 0.70
Nodes (4): mounted(), register(), replaced(), sync()

### Community 123 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 124 - "account"
Cohesion: 0.08
Nodes (25): current-password, delete-blocked-last-owner, delete-blocked-unsettled, delete-confirm, delete-description, delete-submit, delete-title, deleted-description (+17 more)

### Community 125 - "initRoutes"
Cohesion: 0.09
Nodes (29): accountRoutes(), TestLimitBody(), cacheHeaders(), initRoutes(), limitBody(), registerAssets(), TestAssetCaching(), DeleteCookie() (+21 more)

### Community 126 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.09
Nodes (4): choreTurnFromForm(), notice(), settingsPath(), RenderTempl()

### Community 127 - "account"
Cohesion: 0.08
Nodes (25): current-password, delete-blocked-last-owner, delete-blocked-unsettled, delete-confirm, delete-description, delete-submit, delete-title, deleted-description (+17 more)

### Community 128 - "mustCreateEvent"
Cohesion: 0.30
Nodes (14): calendarEvents(), dailyEvent(), eventInput(), eventOn(), eventTarget(), mustCreateEvent(), mustOccurrence(), TestEventCap() (+6 more)

### Community 129 - "appearance"
Cohesion: 0.25
Nodes (8): mode, mode-dark, mode-light, mode-system, theme, theme-home, theme-plain, appearance

### Community 131 - "common"
Cohesion: 0.20
Nodes (10): cancel, close, delete, former-member, link-invalid, request-failed, save, saved (+2 more)

### Community 134 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 136 - "mail"
Cohesion: 0.12
Nodes (17): mail, account-deleted-body, account-deleted-subject, account-erased-body, account-erased-subject, data-export-body, data-export-subject, email-change-body (+9 more)

### Community 137 - "appearance"
Cohesion: 0.25
Nodes (8): mode, mode-dark, mode-light, mode-system, theme, theme-home, theme-plain, appearance

### Community 139 - "MemberName"
Cohesion: 0.13
Nodes (27): CategoryName(), Expense, balanceRows(), csvAmount(), csvText(), expenseRows(), AttachedFile, FileFilter (+19 more)

### Community 141 - "avatar"
Cohesion: 0.18
Nodes (11): cancel, choose, crop-hint, description, invalid, remove, remove-confirm, title (+3 more)

### Community 142 - "tailwind"
Cohesion: 0.33
Nodes (7): preconditions, msg, sh, cmds, desc, preconditions, tailwind

### Community 143 - "TestDeleteAndRestoreAccount"
Cohesion: 0.17
Nodes (31): addTestSession(), countRows(), isDeleted(), newTestEmail(), setTestPassword(), TestChangeEmail(), TestChangePassword(), TestDeleteAccountBlocked() (+23 more)

### Community 146 - "registration-page"
Cohesion: 0.33
Nodes (6): registration-page, account-exists, already-have-account, description, submit, title

### Community 147 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 148 - "ListExportExpensesRow"
Cohesion: 0.29
Nodes (5): ListExportExpensesRow, ListExportSharesRow, exportFixture(), ListExportExpensesParams, ListExportSharesParams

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

### Community 156 - "Variants"
Cohesion: 0.14
Nodes (23): ActionProps, CancelProps, Size, Variant, Variants(), Calendar(), dateAttr(), isoDate() (+15 more)

### Community 157 - "Deploy"
Cohesion: 0.29
Nodes (7): At a glance, Deploy, Good to know, Postgres major upgrade, Rollback, Settings, Upgrade

### Community 158 - "home-page"
Cohesion: 0.25
Nodes (8): home-page, create-submit, create-title, greeting, households, join-submit, join-title, no-households

### Community 159 - "expense-split.js"
Cohesion: 0.83
Nodes (3): parseCents(), splitEqual(), update()

### Community 161 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 162 - "Renderer"
Cohesion: 0.47
Nodes (3): notFound(), New(), Renderer

### Community 164 - "membershipFromContext"
Cohesion: 0.14
Nodes (4): expenseInputError(), sendCSV(), membershipFromContext(), FileTarget

### Community 165 - "useClick"
Cohesion: 0.39
Nodes (5): useClick(), getNextOpen(), onClick(), onMouseDown(), setOpenWithTouchDelay()

### Community 166 - "github.com/jackc/pgx/v5/pgtype.UUID"
Cohesion: 0.02
Nodes (110): ListExpenseSharesRow, LockExpenseSharesRow, ListHouseholdsOfUserRow, ListActiveInvitesRow, ListMessagesRow, RecurringExpense, ListNotesRow, GetShoppingListRow (+102 more)

### Community 167 - "confirm-email"
Cohesion: 0.33
Nodes (6): done-description, done-title, invalid-description, taken-description, taken-title, confirm-email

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

### Community 179 - "Redirect"
Cohesion: 0.10
Nodes (10): hxLocation(), IsRequestHTMX(), setLanguageCookie(), Redirect(), reload(), stayInPlace(), Handlers, Helpers in [handlers.go](handlers.go) (+2 more)

### Community 180 - "count"
Cohesion: 0.67
Nodes (4): one, other, count, count

### Community 181 - "scripts-watch"
Cohesion: 0.67
Nodes (3): cmds, desc, scripts-watch

### Community 183 - "seed"
Cohesion: 0.67
Nodes (6): check(), examplePNG(), must(), seed(), seedExpenses(), seedShopping()

### Community 184 - "Event"
Cohesion: 0.09
Nodes (32): GetHouseholdRow, Event, canChangeEvent(), checkOccurrence(), clockOf(), copyEvent(), DateOnly(), daysBetween() (+24 more)

### Community 185 - "lastTopLevelColon"
Cohesion: 0.67
Nodes (3): lastTopLevelColon(), twImportantToV3(), twImportantToV4()

### Community 186 - "tailwind-version"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, tailwind-version

### Community 187 - "Backup"
Cohesion: 0.29
Nodes (7): Alert, An older dump, Backup, Config (`.env`), Newest dump, Restore, Try it on scratch copies first

### Community 188 - "seed"
Cohesion: 0.50
Nodes (4): cmds, desc, dotenv, seed

### Community 190 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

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

### Community 199 - "confirm-email"
Cohesion: 0.33
Nodes (6): done-description, done-title, invalid-description, taken-description, taken-title, confirm-email

### Community 201 - "Roommates"
Cohesion: 0.33
Nodes (5): Commands, Conventions, graphify, Roommates, UI changes

### Community 202 - "Roommates"
Cohesion: 0.33
Nodes (6): Contents, Development, Docker and deploy, Prerequisites, Quick start, Roommates

### Community 204 - "build"
Cohesion: 0.40
Nodes (5): cmds, desc, task, cmds, build

### Community 205 - "jump-nav.js"
Cohesion: 0.70
Nodes (4): line(), queue(), section(), update()

### Community 206 - "invite-page"
Cohesion: 0.33
Nodes (6): invite-page, code, description, invalid, join, title

### Community 207 - "loadFlat"
Cohesion: 0.33
Nodes (6): isPlural(), loadFlat(), placeholders(), TestIsPlural(), TestLocalesMatchDefault(), TestPlaceholders()

### Community 208 - "home-page"
Cohesion: 0.25
Nodes (8): home-page, create-submit, create-title, greeting, households, join-submit, join-title, no-households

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
Cohesion: 0.40
Nodes (3): APP_VERSION, confirm(), update.sh script

### Community 217 - "Major upgrade"
Cohesion: 0.33
Nodes (5): Files, Major upgrade, Postgres, Started the new version too early, Steps

### Community 220 - "testUUID"
Cohesion: 0.18
Nodes (8): TestCopyInputFormOrder(), TestExpenseCleanField(), TestNetDebts(), testUUID(), rewriteImagePlaceholders(), TestRewriteImagePlaceholders(), TestValidReaction(), validReaction()

### Community 221 - "app-key.sh"
Cohesion: 0.90
Nodes (4): admin(), must(), new_secret(), app-key.sh script

### Community 227 - "popover_templ.go"
Cohesion: 0.09
Nodes (28): FormatSize(), printer(), TestFormatPerLanguage(), GetLocaleString(), Content(), Description(), Header(), Popover() (+20 more)

## Knowledge Gaps
- **4 isolated node(s):** `npx`, `@playwright/mcp`, `roommates`, `APP_VERSION`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1356 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **43 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `et` connect `et` to `common`, `appearance`, `avatar`, `household`, `registration-page`, `expenses`, `shopping`, `emoji`, `mail`, `payment`, `notes`, `files`, `confirm-email`, `nav`, `invite-page`, `home-page`, `data-export`, `chat`, `push`, `export`, `account`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **What connects `npx`, `@playwright/mcp`, `roommates` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.053606065949567974 - nodes in this community are weakly interconnected._
- **Why does `T()` connect `T` to `handlers.go`, `choreFromContext`, `schedulePicker`, `alertdialog_templ.go`, `github.com/a-h/templ.Component`, `MemberName`, `context.Context`, `.renderEvent`, `LoadLocales`, `CN`, `membershipFromContext`, `github.com/jackc/pgx/v5/pgtype.UUID`, `newEmailToken`, `card_templ.go`, `.UpdateNote`, `Redirect`, `Membership`, `Membership`, `RecurringRow`, `rowsAffected`, `InternalError`, `appShell`, `ShortUUID`, `popover_templ.go`, `Chat`, `RenderTemplStatus`, `.shoppingAction`, `initRoutes`, `github.com/gin-gonic/gin.Context`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `en` be split into smaller, more focused modules?**
  _Cohesion score 0.05128205128205128 - nodes in this community are weakly interconnected._
- **Why does `Services` connect `ShortUUID` to `TestDeleteAndRestoreAccount`?**
  _High betweenness centrality (0.008) - this node is a cross-community bridge._
- **Should `et` be split into smaller, more focused modules?**
  _Cohesion score 0.05128205128205128 - nodes in this community are weakly interconnected._