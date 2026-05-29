# Project Map

## Project: 

## Structure

`-- /

## Symbols


### internal\middleware\request_logger.go

- **RequestLoggerMiddleware** (function go) 
- **GetRequestID** (function go) 

### internal\service\scanner_test.go

- **containsExpected** (function go) 
- **TestFileScanner** (function go) 
- **TestGetExtension** (function go) 
- **TestGenerateUUIDFromPath** (function go) 
- **TestDetectMimeType** (function go) 

### internal\service\mime.go

- **GetExtension** (function go) 
- **DetectMimeTypeWithContent** (function go) 
- **DetectMimeType** (function go) 
- **GetFileInfoFromRecord** (function go) 
- **getMimeFromExtension** (function go) 

### internal\middleware\logger.go

- **Sync** (function go) 
- **InitLogger** (function go) 

### internal\middleware\ratelimit.go

- **init** (function go) 
- **RateLimitMiddleware** (function go) 
- **isAllowed** (method go) 
- **cleanup** (method go) 

### internal\middleware\session.go

- **SessionAuthMiddleware** (function go) 
- **CombinedAuthMiddleware** (function go) 

### internal\database\sqlite_test.go

- **TestGetFileByUUIDNotFound** (function go) 
- **TestFileExists** (function go) 
- **TestInitDB** (function go) 
- **setupTestDB** (function go) 
- **TestInsertAndGetFile** (function go) 
- **TestGetFilesByDir** (function go) 
- **TestDeleteFile** (function go) 

### internal\database\sqlite.go

- **InsertFile** (function go) 
- **GetFileByUUID** (function go) 
- **FileExists** (function go) 
- **createTables** (function go) 
- **Close** (function go) 
- **DeleteFile** (function go) 
- **GetFilesByDir** (function go) 
- **InitDB** (function go) 

### internal\model\response.go

- **Error** (method go) 
- **NewAppError** (function go) 

### internal\handler\auth.go

- **Login** (method go) 
- **GetCurrentUser** (method go) 
- **Logout** (method go) 
- **RespondErrorWithStatus** (function go) 
- **NewAuthHandler** (function go) 
- **ChangePassword** (method go) 

### internal\repository\sqlite.go

- **UpdateToken** (method go) 
- **GetTokenByToken** (method go) 
- **InsertFile** (method go) 
- **FileExists** (method go) 
- **InsertFolder** (method go) 
- **DeleteToken** (method go) 
- **generateRandomPassword** (function go) 
- **Close** (method go) 
- **ListUsers** (method go) 
- **DeleteFile** (method go) 
- **DeleteUser** (method go) 
- **DeleteSession** (method go) 
- **UpdateUser** (method go) 
- **GetSessionByID** (method go) 
- **InsertSession** (method go) 
- **NewSQLiteRepository** (function go) 
- **GetTokenByID** (method go) 
- **NewSQLiteRepositoryFromDB** (function go) 
- **GetFileByUUID** (method go) 
- **GetFilesByCode** (method go) 
- **DeleteFolder** (method go) 
- **InsertToken** (method go) 
- **ListTokens** (method go) 
- **UpdateFolder** (method go) 
- **GetFoldersByParent** (method go) 
- **ListAllFolders** (method go) 
- **ListFiles** (method go) 
- **GetFilesByFolder** (method go) 
- **DeleteExpiredSessions** (method go) 
- **GetFoldersByCode** (method go) 
- **InsertUser** (method go) 
- **createDefaultAdmin** (method go) 
- **ValidateToken** (method go) 
- **createTables** (method go) 
- **Ping** (method go) 
- **GetUserByID** (method go) 
- **GetUserByUsername** (method go) 
- **GetFolderByID** (method go) 

### internal\middleware\cors.go

- **CORSMiddleware** (function go) 
- **CORSMiddlewareRelaxed** (function go) 

### internal\handler\file.go

- **DeleteFile** (method go) 
- **NewFileHandler** (function go) 
- **GetFilesByDir** (method go) 
- **ServeFile** (method go) 
- **ListFiles** (method go) 
- **GetFileInfo** (method go) 

### internal\middleware\auth.go

- **NewRepositoryTokenValidator** (function go) 
- **ValidateToken** (method go) 
- **NewCompositeTokenValidator** (function go) 
- **AuthMiddleware** (function go) 
- **NewConfigTokenValidator** (function go) 

### internal\config\config.go

- **Load** (function go) 
- **GetBaseURL** (function go) 
- **GetAddress** (function go) 
- **checkWritable** (function go) 
- **Validate** (function go) 
- **checkReadable** (function go) 
- **getDir** (function go) 

### cmd\quickfs\main.go

- **main** (function go) 

### internal\service\watcher.go

- **Start** (method go) 
- **watchLoop** (method go) 
- **syncFile** (method go) 
- **onWrite** (method go) 
- **handleEvent** (method go) 
- **onCreate** (method go) 
- **NewFileWatcher** (function go) 
- **onRemove** (method go) 
- **StopFileWatcher** (function go) 
- **StartFileWatcher** (function go) 

### internal\service\scanner.go

- **getOrCreateFolder** (method go) 
- **NewFileScanner** (function go) 
- **ScanAndSync** (method go) 
- **StartFileScanner** (function go) 
- **generateUUIDFromPath** (function go) 

### internal\handler\admin.go

- **GetStats** (method go) 
- **ScanFiles** (method go) 
- **NewAdminHandler** (function go) 

### internal\middleware\recovery.go

- **RecoveryMiddleware** (function go) 

### internal\middleware\validation.go

- **ValidateUUIDMiddleware** (function go) 
- **ValidateDirParam** (function go) 
- **ValidateUUID** (function go) 

### internal\handler\response.go

- **RespondNotFound** (function go) 
- **RespondError** (function go) 
- **RespondSuccess** (function go) 
- **RespondBadRequest** (function go) 
- **RespondServerError** (function go) 

### internal\handler\upload.go

- **NewUploadHandler** (function go) 
- **processSingleFile** (method go) 
- **QueryByCode** (method go) 
- **UploadMultipleFiles** (method go) 
- **UploadFile** (method go) 
- **detectMimeTypeFromReader** (function go) 

### internal\handler\folder.go

- **NewFolderHandler** (function go) 
- **buildFolderTree** (method go) 
- **GetFolderFiles** (method go) 
- **GetFolderTree** (method go) 
- **CreateFolder** (method go) 
- **DeleteFolder** (method go) 
- **ListFolders** (method go) 

## Relations


### Calls

- go:internal\config\config.go:Load -> go:internal\config\config.go:Validate
- go:internal\config\config.go:Load -> go:internal\config\config.go:checkWritable
- go:internal\config\config.go:Load -> go:internal\config\config.go:getDir
- go:internal\database\sqlite.go:InitDB -> go:internal\repository\sqlite.go:createTables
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
