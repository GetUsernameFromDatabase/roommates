# Graph Report - roommates  (2026-12-05)

## Corpus Check
- 377 files · ~451,604 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 74 file(s) not represented in the graph (top: .templ 54, (none) 9, .css 5)

## Summary
- 4603 nodes · 20392 edges · 232 communities (174 shown, 58 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 1416 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3e9ec77c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- testing.T
- handlers.go
- Message
- en
- et
- ListActiveMembersRow
- github.com/jackc/pgx/v5/pgtype.Date
- vars
- deleteHousehold
- LKMessage
- github.com/a-h/templ.Component
- CalendarItem
- components.json
- block-secret-files.sh
- go
- context.Context
- expenses
- household
- household
- permissions
- formatters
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
- state
- noRowsAs
- shoppingListContent
- notes
- initRoutes
- select.js
- floating_ui_dom.js
- environment
- files
- RandomID
- github.com/a-h/templ.Attributes
- notes
- emoji.js
- GetLocaleString
- github.com/a-h/templ.Component
- choreTestHousehold
- migrations.go
- use_hover.js
- NewHouseholdMember
- .renderEvent
- app
- T
- files
- Membership
- Queries
- TestNotifyRecurringDue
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
- Calendar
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
- login-page
- cloudflared
- composite.js
- Props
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
- .inTx
- switch.js
- mounted
- scroll_lock.js
- account
- .UpdateNote
- choreFromContext
- account
- DefaultService
- appearance
- common
- popover.js
- mail
- appShell
- avatar.js
- login-page
- avatar
- tailwind
- testing.T
- registration-page
- floating_focus_manager.js
- Props
- common
- useListNavigation
- server
- restart-signal
- dev
- Browser check
- backup.sh
- payment
- schedulePicker
- home-page
- expense-split.js
- checkbox.js
- Redirect
- LK
- membershipFromContext
- useClick
- ListExportExpensesRow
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
- invite-page
- time.Time
- confirm-email
- tailwind-version
- Props
- seed
- invite-page
- playwright
- icon.go
- Props
- deleted-with-keep
- deleted-with
- deleted-with-keep
- deleted-with
- restart-watch
- DataExportStatus
- .ToggleReaction
- startExpiredSessionCleanup
- FieldError
- build
- jump-nav.js
- lastTopLevelColon
- Props
- home-page
- LockChoreParams
- isRoutesSel
- fmt
- lint
- test
- AccountDeleteBlocked
- update.sh
- fieldClasses
- CalendarGrid
- ContentProps
- ContentProps
- app-key.sh
- Size
- initialChecked
- initialValue
- Props
- LegendProps
- AddonProps
- Props
- ContentProps
- TriggerProps
- ContentProps

## God Nodes (most connected - your core abstractions)
1. `T()` - 187 edges
2. `Membership` - 118 edges
3. `CN()` - 111 edges
4. `T()` - 103 edges
5. `newTestService()` - 95 edges
6. `membershipFromContext()` - 94 edges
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

## Communities (232 total, 58 thin omitted)

### Community 0 - "testing.T"
Cohesion: 0.08
Nodes (60): TestActivity(), TestActivityMembers(), TestActivityNotes(), TestActivityShopping(), TestAvatars(), TestChat(), TestChatFileRefs(), TestChatReactions() (+52 more)

### Community 1 - "handlers.go"
Cohesion: 0.14
Nodes (36): ctxKey, ctxState, Direction(), flattenClasses(), twMapTokens(), twReorder(), WithDirection(), GetPendingSettlements() (+28 more)

### Community 2 - "Message"
Cohesion: 0.33
Nodes (9): Message, MessageFile, Reaction, reactionNames(), endsRun(), sameRun(), splitFiles(), startsRun() (+1 more)

### Community 3 - "en"
Cohesion: 0.05
Nodes (37): title, done-description, done-title, invalid-description, taken-description, taken-title, en, app (+29 more)

### Community 4 - "et"
Cohesion: 0.05
Nodes (39): title, mode, mode-dark, mode-light, mode-system, theme, theme-home, theme-plain (+31 more)

### Community 5 - "ListActiveMembersRow"
Cohesion: 0.10
Nodes (40): ListActiveMembersRow, memberUserID(), EventDetail, HouseholdOverview, Variants(), Checkbox(), accountOutcome(), eventEdit() (+32 more)

### Community 6 - "github.com/jackc/pgx/v5/pgtype.Date"
Cohesion: 0.03
Nodes (43): ListExpensesRow, UpdateExpenseParams, ClaimChoreNotifiedParams, ClaimChoreNudgedParams, ClaimEventReminderParams, CountUpcomingEventsParams, DeleteDetachedEventsParams, DeleteEventExceptionsParams (+35 more)

### Community 7 - "vars"
Cohesion: 0.20
Nodes (9): use_gitignore, vars, PORT, TAILWIND_INPUT, TAILWIND_OUTPUT, TAILWIND_VERSION, VERSION, version (+1 more)

### Community 8 - "deleteHousehold"
Cohesion: 0.17
Nodes (23): Props, HouseholdSettings, Action(), AlertDialog(), Cancel(), Content(), Description(), Footer() (+15 more)

### Community 9 - "LKMessage"
Cohesion: 0.07
Nodes (23): LKMessage, TestChangePasswordIsValid(), TestChangeUsernameIsValid(), validateCurrentPassword(), EmailForm, ResetPassword, Household, IsModelValid() (+15 more)

### Community 10 - "github.com/a-h/templ.Component"
Cohesion: 0.09
Nodes (59): GetUserRow, FormatIBAN(), NormalizeIBAN(), TestIBAN(), ValidIBAN(), PurgeDate(), PaymentDetails, Button() (+51 more)

### Community 11 - "CalendarItem"
Cohesion: 0.16
Nodes (25): CalendarItem, calendarSwap(), calendarAgenda(), calendarAgendaDay(), calendarAgendaMore(), calendarCell(), calendarChip(), calendarDayList() (+17 more)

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
Nodes (96): ListHouseholdsOfUserRow, ListBuyAgainRow, Store, New(), GetHouseholds(), WithHouseholds(), householdName(), ClaimPendingDataExportRow (+88 more)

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
Cohesion: 0.08
Nodes (24): paths, rules, allow-empty, formatters, enable, exclusions, settings, ignore-string-values (+16 more)

### Community 21 - "Roommates"
Cohesion: 0.05
Nodes (34): Certificates, Generate the certificate, Install mkcert, Assets, Third-party files, Alert, An older dump, Backup (+26 more)

### Community 22 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 23 - "github.com/jackc/pgx/v5/pgtype.UUID"
Cohesion: 0.02
Nodes (106): ListExpenseSharesRow, LockExpenseSharesRow, GetHouseholdRow, ListActiveInvitesRow, ListMessageReactionsRow, ListMessagesRow, RecurringExpense, ListNotesRow (+98 more)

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
Cohesion: 0.06
Nodes (15): GetUserCredentialsRow, InsertUserParams, WithLocale(), LoginRequest, NormalizeEmail(), TestZipName(), uniqueZipName(), zipJSON() (+7 more)

### Community 41 - "emoji"
Cohesion: 0.07
Nodes (30): button, categories-label, category-activities, category-animals, category-custom, category-flags, category-food, category-objects (+22 more)

### Community 42 - "emoji"
Cohesion: 0.07
Nodes (30): button, categories-label, category-activities, category-animals, category-custom, category-flags, category-food, category-objects (+22 more)

### Community 43 - "state"
Cohesion: 0.33
Nodes (6): Close(), CloseFor(), state(), Trigger(), TriggerFor(), ctxState

### Community 44 - "noRowsAs"
Cohesion: 0.07
Nodes (17): listName(), isUniqueViolation(), Chat, Upload, hashToken(), householdSettled(), insertStoredFile(), noRowsAs() (+9 more)

### Community 45 - "shoppingListContent"
Cohesion: 0.20
Nodes (19): ListShoppingItemsRow, ShoppingList, N(), unescapeJSON(), N(), deleteConfirm(), deleteKeepConfirm(), newExpenseURL() (+11 more)

### Community 46 - "notes"
Cohesion: 0.05
Nodes (42): notes, back, body, body-hint, bold, cancel, delete, delete-confirm (+34 more)

### Community 47 - "initRoutes"
Cohesion: 0.09
Nodes (28): accountRoutes(), TestLimitBody(), cacheHeaders(), initRoutes(), limitBody(), registerAssets(), TestAssetCaching(), DeleteCookie() (+20 more)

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

### Community 52 - "RandomID"
Cohesion: 0.15
Nodes (12): RandomID(), Dialog(), initialOpen(), Popover(), initialValue(), Select(), languageItems(), languageLabel() (+4 more)

### Community 53 - "github.com/a-h/templ.Attributes"
Cohesion: 0.03
Nodes (63): ActionProps, DescriptionProps, TitleProps, DescriptionProps, FooterProps, HeaderProps, MediaProps, OverlayProps (+55 more)

### Community 54 - "notes"
Cohesion: 0.05
Nodes (42): notes, back, body, body-hint, bold, cancel, delete, delete-confirm (+34 more)

### Community 55 - "emoji.js"
Cohesion: 0.43
Nodes (5): emojiAboveSheet(), emojiClose(), emojiInsert(), emojiLoad(), emojiPanel()

### Community 56 - "GetLocaleString"
Cohesion: 0.14
Nodes (12): balanceRows(), csvAmount(), csvComma(), csvText(), writeCSV(), FormatSize(), printer(), GetLocaleString() (+4 more)

### Community 57 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (90): ReplyPreview, CN(), DirectionAttributes(), Action(), Alert(), Description(), Title(), Media() (+82 more)

### Community 58 - "choreTestHousehold"
Cohesion: 0.15
Nodes (32): choreTestHousehold(), doneErr(), everyDayChore(), historyKinds(), logErr(), mustChore(), mustCreateChore(), mustLatestLog() (+24 more)

### Community 59 - "migrations.go"
Cohesion: 0.06
Nodes (46): ensureDatabasePool(), main(), newRouteTest(), randomUUID(), send(), TestDeletedHouseholdIsReadOnly(), TestHouseholdRoutesHideFromStrangers(), InitGinEngine() (+38 more)

### Community 60 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 61 - "NewHouseholdMember"
Cohesion: 0.24
Nodes (7): NewHouseholdMember(), notFound(), WithPendingSettlements(), WithUnreadChat(), WithMembership(), New(), Renderer

### Community 62 - ".renderEvent"
Cohesion: 0.21
Nodes (5): calendarDayPath(), eventFormError(), eventFromContext(), eventInputFromForm(), eventOn()

### Community 63 - "app"
Cohesion: 0.12
Nodes (16): dir, flatten, taskfile, cmds, desc, includes, app, cmds (+8 more)

### Community 64 - "T"
Cohesion: 0.06
Nodes (89): readOnly(), ActivityRow, CategoryName(), Expense, ExpenseFilter, expenseRows(), AttachedFile, FileFilter (+81 more)

### Community 65 - "files"
Cohesion: 0.05
Nodes (38): files, added-by, all, any-place, any-type, attachments, delete-confirm, delete-keep (+30 more)

### Community 66 - "Membership"
Cohesion: 0.16
Nodes (12): Chore, choreInput(), choreUndoable(), cleanChore(), firstAssignee(), ChoreInput, ChoreTurn, lockChore() (+4 more)

### Community 67 - "Queries"
Cohesion: 0.04
Nodes (45): Queries, GetExpenseRow, InsertExpenseParams, ListDebtItemsRow, ListPendingSettlementsRow, ListRecurringParams, ListRecurringRow, ListRecurringSharesRow (+37 more)

### Community 68 - "TestNotifyRecurringDue"
Cohesion: 0.36
Nodes (9): TestCalendarOverdueRecurring(), daysAgo(), mustRecurring(), recurringInput(), TestNotifyRecurringDue(), TestRecurringChanges(), TestRecurringDrafts(), TestRecurringStaleEdit() (+1 more)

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
Cohesion: 0.16
Nodes (7): ListFilesRow, cleanFileName(), FileMeta, FileTarget, SplitFileName(), TestSplitFileName(), ListFilesParams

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

### Community 82 - "Calendar"
Cohesion: 0.52
Nodes (7): Calendar(), dateAttr(), isoDate(), matcherJSON(), modifiersJSON(), selectedJSON(), toJSON()

### Community 83 - "vendor-assets.go"
Cohesion: 0.06
Nodes (36): InitLogger(), flattenYAML(), generateOutputContent(), isPlural(), main(), parseLocaleYml(), pathToConst(), toConstName() (+28 more)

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
Cohesion: 0.08
Nodes (4): choreNextNotice(), notice(), sendCSV(), stayInPlace()

### Community 94 - "Subscription"
Cohesion: 0.10
Nodes (11): Message, Subscription, newFakeStore(), newFakePusher(), TestValidPushSubscription(), validPushSubscription(), Keys, LogPusher (+3 more)

### Community 95 - "options"
Cohesion: 0.22
Nodes (13): logging, logging, restart, volumes, logging, logging, driver, options (+5 more)

### Community 96 - "RenderTemplStatus"
Cohesion: 0.12
Nodes (12): safeNextPath(), RenderTemplStatus(), stay(), ParseShortUUID(), ShortUUID(), URL(), TestCursorRoundTrip(), ValidReminderHour() (+4 more)

### Community 97 - "chat"
Cohesion: 0.09
Nodes (23): attach, cancel-reply, copy, delete-confirm, empty, file-gone, files-too-large, length (+15 more)

### Community 98 - "chat"
Cohesion: 0.09
Nodes (23): attach, cancel-reply, copy, delete-confirm, empty, file-gone, files-too-large, length (+15 more)

### Community 99 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 100 - "login-page"
Cohesion: 0.29
Nodes (7): login-page, create-account, enter-credentials-description, forgot-password, invalid-credentials, no-account, sign-in

### Community 101 - "cloudflared"
Cohesion: 0.22
Nodes (9): condition, command, depends_on, environment, profiles, restart, app, TUNNEL_TOKEN (+1 more)

### Community 102 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 103 - "Props"
Cohesion: 0.17
Nodes (13): ActionProps, CancelProps, Size, Type, Variant, inputGroupButtonClasses(), CaptionLayout, DateLib (+5 more)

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
Cohesion: 0.15
Nodes (11): buildMessage(), Mailer, Message, isLocalHost(), New(), TestBuildMessage(), TestIsLocalHost(), TestNewDefaultPort() (+3 more)

### Community 112 - "tasks"
Cohesion: 0.22
Nodes (9): desc, tasks, generate, templ, vendor, cmds, desc, cmds (+1 more)

### Community 113 - "export"
Cohesion: 0.11
Nodes (19): export, balance, balances, category, counterpart, currency, date, expenses-long (+11 more)

### Community 115 - "InternalError"
Cohesion: 0.12
Nodes (7): settingsPath(), sessionUserID(), InternalError(), setLanguageCookie(), reload(), Language, FromGinContext()

### Community 116 - ".inTx"
Cohesion: 0.16
Nodes (3): GetInviteByCodeRow, NormalizeInviteCode(), ownerActsOnMember()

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

### Community 125 - ".UpdateNote"
Cohesion: 0.27
Nodes (5): noteFromForm(), noteLengthMessage(), noteSaveError(), withNoteImages(), Note

### Community 126 - "choreFromContext"
Cohesion: 0.19
Nodes (5): choreFormError(), choreFromContext(), choreInputFromForm(), choreTurnFromForm(), ChoreUndo

### Community 127 - "account"
Cohesion: 0.08
Nodes (25): current-password, delete-blocked-last-owner, delete-blocked-unsettled, delete-confirm, delete-description, delete-submit, delete-title, deleted-description (+17 more)

### Community 128 - "DefaultService"
Cohesion: 0.14
Nodes (25): loggedKinds(), TestActivityMoney(), wantKinds(), calendarEvents(), dailyEvent(), eventInput(), eventOn(), eventTarget() (+17 more)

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

### Community 137 - "appShell"
Cohesion: 0.23
Nodes (13): HouseholdNav, pageTitle(), appShell(), ChatBadge(), householdMenu(), householdNav(), householdNavItem(), householdTopBar() (+5 more)

### Community 139 - "login-page"
Cohesion: 0.29
Nodes (7): login-page, create-account, enter-credentials-description, forgot-password, invalid-credentials, no-account, sign-in

### Community 141 - "avatar"
Cohesion: 0.18
Nodes (11): cancel, choose, crop-hint, description, invalid, remove, remove-confirm, title (+3 more)

### Community 142 - "tailwind"
Cohesion: 0.33
Nodes (7): preconditions, msg, sh, cmds, desc, preconditions, tailwind

### Community 143 - "testing.T"
Cohesion: 0.06
Nodes (79): TestEmptyEnvIsUnset(), TestSetAppearance(), TestChatView(), TestSetLanguage(), TestSafeNextPath(), TestNoteSaveError(), LoadLocales(), isPlural() (+71 more)

### Community 146 - "registration-page"
Cohesion: 0.33
Nodes (6): registration-page, account-exists, already-have-account, description, submit, title

### Community 147 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 148 - "Props"
Cohesion: 0.67
Nodes (3): initialChecked(), Props, Size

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

### Community 156 - "payment"
Cohesion: 0.20
Nodes (10): payment, copy-iban, description, iban, iban-invalid, name, name-invalid, show (+2 more)

### Community 157 - "schedulePicker"
Cohesion: 0.39
Nodes (5): scheduleEvery(), schedulePicker(), segmented(), schedulePick, segmentOption

### Community 158 - "home-page"
Cohesion: 0.25
Nodes (8): home-page, create-submit, create-title, greeting, households, join-submit, join-title, no-households

### Community 159 - "expense-split.js"
Cohesion: 0.83
Nodes (3): parseCents(), splitEqual(), update()

### Community 161 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 162 - "Redirect"
Cohesion: 0.12
Nodes (11): backTo(), chatView(), optionalUUID(), GetHeader(), hxLocation(), IsRequestHTMX(), Redirect(), swapMainOnError() (+3 more)

### Community 163 - "LK"
Cohesion: 0.13
Nodes (21): LK, NotificationSetting, MergeAttributes(), Tooltip(), Trigger(), eventTime(), householdMenuItem(), NoteBody() (+13 more)

### Community 164 - "membershipFromContext"
Cohesion: 0.12
Nodes (6): expenseInputError(), membershipFromContext(), pageError(), RenderTempl(), ShoppingItem, FileTargetLoader

### Community 165 - "useClick"
Cohesion: 0.39
Nodes (5): useClick(), getNextOpen(), onClick(), onMouseDown(), setOpenWithTouchDelay()

### Community 166 - "ListExportExpensesRow"
Cohesion: 0.29
Nodes (5): ListExportExpensesRow, ListExportSharesRow, exportFixture(), ListExportExpensesParams, ListExportSharesParams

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

### Community 183 - "invite-page"
Cohesion: 0.33
Nodes (6): invite-page, code, description, invalid, join, title

### Community 184 - "time.Time"
Cohesion: 0.05
Nodes (68): Event, newEventInput(), canChangeEvent(), checkOccurrence(), choreRepeats(), clockOf(), copyEvent(), DateOnly() (+60 more)

### Community 185 - "confirm-email"
Cohesion: 0.33
Nodes (6): done-description, done-title, invalid-description, taken-description, taken-title, confirm-email

### Community 186 - "tailwind-version"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, tailwind-version

### Community 187 - "Props"
Cohesion: 0.33
Nodes (6): variantClasses(), Align, Props, ReactionsProps, Side, Variant

### Community 188 - "seed"
Cohesion: 0.50
Nodes (4): cmds, desc, dotenv, seed

### Community 189 - "invite-page"
Cohesion: 0.33
Nodes (6): invite-page, code, description, invalid, join, title

### Community 190 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 192 - "icon.go"
Cohesion: 0.73
Nodes (5): attrString(), generateSVG(), getIconContent(), Icon(), Props

### Community 193 - "Props"
Cohesion: 0.70
Nodes (3): badgeClasses(), Props, Variant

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

### Community 207 - "Props"
Cohesion: 0.67
Nodes (3): Props, Variant, variantClasses()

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
Cohesion: 0.67
Nodes (3): APP_VERSION, confirm(), update.sh script

### Community 217 - "fieldClasses"
Cohesion: 0.67
Nodes (3): fieldClasses(), Orientation, Props

### Community 218 - "CalendarGrid"
Cohesion: 1.00
Nodes (3): CalendarGrid(), calendarWeeks(), TestCalendarGrid()

### Community 219 - "ContentProps"
Cohesion: 0.67
Nodes (3): Align, ContentProps, Side

### Community 221 - "app-key.sh"
Cohesion: 0.90
Nodes (4): admin(), must(), new_secret(), app-key.sh script

## Knowledge Gaps
- **4 isolated node(s):** `npx`, `@playwright/mcp`, `roommates`, `APP_VERSION`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1351 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **58 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `et` connect `et` to `common`, `login-page`, `avatar`, `household`, `registration-page`, `payment`, `expenses`, `shopping`, `emoji`, `mail`, `notes`, `confirm-email`, `invite-page`, `files`, `nav`, `home-page`, `data-export`, `chat`, `push`, `export`, `account`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **What connects `npx`, `@playwright/mcp`, `roommates` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.07788461538461539 - nodes in this community are weakly interconnected._
- **Why does `T()` connect `T` to `handlers.go`, `ListActiveMembersRow`, `deleteHousehold`, `appShell`, `github.com/a-h/templ.Component`, `CalendarItem`, `context.Context`, `testing.T`, `schedulePicker`, `Redirect`, `LK`, `membershipFromContext`, `newEmailToken`, `noRowsAs`, `shoppingListContent`, `initRoutes`, `RandomID`, `GetLocaleString`, `github.com/a-h/templ.Component`, `time.Time`, `.renderEvent`, `Membership`, `Queries`, `github.com/gin-gonic/gin.Context`, `RenderTemplStatus`, `InternalError`, `.inTx`, `.UpdateNote`, `choreFromContext`?**
  _High betweenness centrality (0.012) - this node is a cross-community bridge._
- **Should `handlers.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13868780704305106 - nodes in this community are weakly interconnected._
- **Why does `en` connect `en` to `appearance`, `mail`, `expenses`, `household`, `common`, `home-page`, `shopping`, `registration-page`, `emoji`, `notes`, `files`, `payment`, `invite-page`, `nav`, `data-export`, `export`, `avatar`, `chat`, `login-page`, `push`, `account`?**
  _High betweenness centrality (0.009) - this node is a cross-community bridge._
- **Should `en` be split into smaller, more focused modules?**
  _Cohesion score 0.05263157894736842 - nodes in this community are weakly interconnected._