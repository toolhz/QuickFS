# Project Map

## Project: 

## Code Statistics

- **Total Lines:** 4734
- **Code Lines:** 3596
- **Blank Lines:** 632
- **Comment Lines:** 506

## Structure

`-- /

## Symbols


### internal\database\sqlite.go

- **Close** (function go) 
- **GetFilesByDir** (function go) 
- **InsertFile** (function go) 
- **InitDB** (function go) 
- **DeleteFile** (function go) 
- **FileExists** (function go) 
- **createTables** (function go) 
- **GetFileByUUID** (function go) 

### internal\config\config.go

- **checkWritable** (function go) 
- **GetAddress** (function go) 
- **GetBaseURL** (function go) 
- **checkReadable** (function go) 
- **Load** (function go) 
- **getDir** (function go) 
- **Validate** (function go) 

### internal\handler\admin.go

- **NewAdminHandler** (function go) 
- **GetStats** (method go) 
- **ScanFiles** (method go) 

### internal\service\mime.go

- **DetectMimeType** (function go) 
- **DetectMimeTypeWithContent** (function go) 
- **getMimeFromExtension** (function go) 
- **GetExtension** (function go) 
- **GetFileInfoFromRecord** (function go) 

### internal\middleware\auth.go

- **AuthMiddleware** (function go) 
- **NewRepositoryTokenValidator** (function go) 
- **NewCompositeTokenValidator** (function go) 
- **ValidateToken** (method go) 
- **NewConfigTokenValidator** (function go) 

### internal\handler\user.go

- **GetUser** (method go) 
- **ListUsers** (method go) 
- **CreateUser** (method go) 
- **NewUserHandler** (function go) 
- **DeleteUser** (method go) 
- **UpdateUser** (method go) 

### internal\handler\auth.go

- **NewAuthHandler** (function go) 
- **Logout** (method go) 
- **RespondErrorWithStatus** (function go) 
- **ChangePassword** (method go) 
- **GetCurrentUser** (method go) 
- **Login** (method go) 

### internal\handler\response.go

- **RespondError** (function go) 
- **RespondSuccess** (function go) 
- **RespondServerError** (function go) 
- **RespondNotFound** (function go) 
- **RespondBadRequest** (function go) 

### internal\service\scanner.go

- **StartFileScanner** (function go) 
- **getOrCreateFolder** (method go) 
- **NewFileScanner** (function go) 
- **ScanAndSync** (method go) 
- **generateUUIDFromPath** (function go) 

### internal\middleware\validation.go

- **ValidateUUID** (function go) 
- **ValidateUUIDMiddleware** (function go) 
- **ValidateDirParam** (function go) 

### internal\service\watcher.go

- **onRemove** (method go) 
- **StopFileWatcher** (function go) 
- **onCreate** (method go) 
- **NewFileWatcher** (function go) 
- **StartFileWatcher** (function go) 
- **onWrite** (method go) 
- **handleEvent** (method go) 
- **syncFile** (method go) 
- **Start** (method go) 
- **watchLoop** (method go) 

### internal\handler\file.go

- **DeleteFile** (method go) 
- **GetFilesByDir** (method go) 
- **ListFiles** (method go) 
- **NewFileHandler** (function go) 
- **GetFileInfo** (method go) 
- **ServeFile** (method go) 

### cmd\quickfs\main.go

- **main** (function go) 

### internal\middleware\session.go

- **SessionAuthMiddleware** (function go) 
- **CombinedAuthMiddleware** (function go) 

### internal\database\sqlite_test.go

- **TestGetFileByUUIDNotFound** (function go) 
- **TestFileExists** (function go) 
- **TestGetFilesByDir** (function go) 
- **TestInitDB** (function go) 
- **TestInsertAndGetFile** (function go) 
- **setupTestDB** (function go) 
- **TestDeleteFile** (function go) 

### internal\middleware\cors.go

- **CORSMiddlewareRelaxed** (function go) 
- **CORSMiddleware** (function go) 

### internal\repository\sqlite.go

- **NewSQLiteRepository** (function go) 
- **ListUsers** (method go) 
- **ListTokens** (method go) 
- **Ping** (method go) 
- **initTables** (method go) 
- **DeleteExpiredSessions** (method go) 
- **GetFoldersByCode** (method go) 
- **UpdateFolder** (method go) 
- **Close** (method go) 
- **GetTokenByToken** (method go) 
- **GetFileByUUID** (method go) 
- **ListFilesWithSearch** (method go) 
- **GetFolderByID** (method go) 
- **InsertUser** (method go) 
- **DeleteFolder** (method go) 
- **InsertFolder** (method go) 
- **UpdateUser** (method go) 
- **DeleteUser** (method go) 
- **createDefaultAdmin** (method go) 
- **DeleteFile** (method go) 
- **FileExists** (method go) 
- **GetFilesByFolder** (method go) 
- **InsertToken** (method go) 
- **GetSessionByID** (method go) 
- **GetFilesByCode** (method go) 
- **DeleteSession** (method go) 
- **InsertFile** (method go) 
- **ListFiles** (method go) 
- **InsertSession** (method go) 
- **GetFoldersByParent** (method go) 
- **ValidateToken** (method go) 
- **ListAllFolders** (method go) 
- **UpdateToken** (method go) 
- **DeleteToken** (method go) 
- **ListFilesByFolder** (method go) 
- **GetUserByID** (method go) 
- **generateRandomPassword** (function go) 
- **GetTokenByID** (method go) 
- **GetUserByUsername** (method go) 

### internal\handler\folder.go

- **NewFolderHandler** (function go) 
- **GetFolderFiles** (method go) 
- **DeleteFolder** (method go) 
- **buildFolderTree** (method go) 
- **GetFolderTree** (method go) 
- **ListFolders** (method go) 
- **CreateFolder** (method go) 

### internal\service\scanner_test.go

- **TestDetectMimeType** (function go) 
- **TestGetExtension** (function go) 
- **containsExpected** (function go) 
- **TestFileScanner** (function go) 
- **TestGenerateUUIDFromPath** (function go) 

### internal\handler\upload.go

- **QueryByCode** (method go) 
- **UploadFile** (method go) 
- **NewUploadHandler** (function go) 
- **detectMimeTypeFromReader** (function go) 
- **processSingleFile** (method go) 
- **UploadMultipleFiles** (method go) 

### internal\middleware\recovery.go

- **RecoveryMiddleware** (function go) 

### internal\middleware\ratelimit.go

- **cleanup** (method go) 
- **isAllowed** (method go) 
- **init** (function go) 
- **RateLimitMiddleware** (function go) 

### internal\model\response.go

- **Error** (method go) 
- **NewAppError** (function go) 

### internal\middleware\logger.go

- **InitLogger** (function go) 
- **Sync** (function go) 

### internal\middleware\request_logger.go

- **RequestLoggerMiddleware** (function go) 
- **GetRequestID** (function go) 

## Relations


### Calls

- go:internal\config\config.go:Load -> go:internal\config\config.go:Validate
- go:internal\config\config.go:Load -> go:internal\config\config.go:checkWritable
- go:internal\config\config.go:Load -> go:internal\config\config.go:getDir
- go:internal\database\sqlite.go:InitDB -> go:internal\database\sqlite.go:createTables
- go:internal\database\sqlite_test.go:TestInitDB -> go:internal\database\sqlite_test.go:setupTestDB
- go:internal\database\sqlite_test.go:TestInitDB -> go:internal\database\sqlite_test.go:setupTestDB
- go:internal\database\sqlite_test.go:TestInitDB -> go:internal\database\sqlite_test.go:setupTestDB
- go:internal\database\sqlite_test.go:TestInitDB -> go:internal\database\sqlite_test.go:setupTestDB
- go:internal\database\sqlite_test.go:TestInitDB -> go:internal\database\sqlite_test.go:setupTestDB
- go:internal\database\sqlite_test.go:TestInitDB -> go:internal\database\sqlite_test.go:setupTestDB
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\auth.go:NewAuthHandler -> go:internal\handler\auth.go:RespondErrorWithStatus
- go:internal\handler\response.go:RespondSuccess -> go:internal\handler\response.go:RespondError
- go:internal\handler\response.go:RespondSuccess -> go:internal\handler\response.go:RespondError
- go:internal\handler\response.go:RespondSuccess -> go:internal\handler\response.go:RespondError
- go:internal\handler\upload.go:NewUploadHandler -> go:internal\handler\upload.go:detectMimeTypeFromReader
- go:internal\handler\upload.go:NewUploadHandler -> go:internal\handler\upload.go:detectMimeTypeFromReader
- go:internal\middleware\auth.go:AuthMiddleware -> go:internal\middleware\auth.go:NewConfigTokenValidator
- go:internal\middleware\auth.go:AuthMiddleware -> go:internal\middleware\auth.go:NewRepositoryTokenValidator
- go:internal\middleware\validation.go:ValidateUUIDMiddleware -> go:internal\middleware\validation.go:ValidateUUID
- go:internal\repository\sqlite.go:NewSQLiteRepository -> go:internal\repository\sqlite.go:generateRandomPassword
- go:internal\service\mime.go:DetectMimeType -> go:internal\service\mime.go:getMimeFromExtension
- go:internal\service\mime.go:DetectMimeType -> go:internal\service\mime.go:getMimeFromExtension
- go:internal\service\scanner.go:NewFileScanner -> go:internal\service\scanner.go:generateUUIDFromPath
- go:internal\service\scanner.go:generateUUIDFromPath -> go:internal\service\scanner.go:NewFileScanner
- go:internal\service\scanner_test.go:TestDetectMimeType -> go:internal\service\scanner_test.go:containsExpected
- go:internal\service\watcher.go:StartFileWatcher -> go:internal\service\watcher.go:NewFileWatcher
