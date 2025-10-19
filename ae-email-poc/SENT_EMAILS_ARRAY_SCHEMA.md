# ✅ Sent Emails Schema Changed to Array Format

## Problem

The `sent_emails` collection was storing `subject` and `email_body` as **nested objects**, but you needed them as **arrays of single-key objects** for better data parsing and flexibility.

### Old Format (Nested Object):
```json
{
  "case_id": "CASE2025-0001",
  "subject": {
    "case_id": "CASE2025-0001",
    "drug_name": "General Report"
  },
  "email_body": {
    "reporter_email": "reports@100mslabs.com"
  }
}
```

### New Format (Array of Single-Key Objects):
```json
{
  "case_id": "CASE2025-0001",
  "subject": [
    {"case_id": "CASE2025-0001"},
    {"drug_name": "General Report"}
  ],
  "email_body": [
    {"reporter_email": "reports@100mslabs.com"}
  ]
}
```

---

## Changes Made

### 1. Updated Model Schema

**File: `models/sent_email.go`**

**Before:**
```go
type SentEmail struct {
    Subject    SubjectField    `bson:"subject"`
    EmailBody  EmailBodyField  `bson:"email_body"`
}
```

**After:**
```go
type SentEmail struct {
    Subject    []map[string]string  `bson:"subject"`    // Array of single-key objects
    EmailBody  []map[string]string  `bson:"email_body"` // Array of single-key objects
}
```

### 2. Added Conversion Helper Functions

**File: `models/sent_email.go`**

Added 4 helper functions to convert between struct and array formats:

1. **`ConvertSubjectToArray(SubjectField) []map[string]string`**
   - Converts SubjectField struct → array of single-key objects
   - Only includes non-empty fields

2. **`ConvertEmailBodyToArray(EmailBodyField) []map[string]string`**
   - Converts EmailBodyField struct → array of single-key objects
   - Only includes non-empty fields

3. **`ConvertArrayToSubject([]map[string]string) SubjectField`**
   - Converts array back → SubjectField struct
   - Used for reading from database

4. **`ConvertArrayToEmailBody([]map[string]string) EmailBodyField`**
   - Converts array back → EmailBodyField struct
   - Used for reading from database

**Example Usage:**
```go
// Convert struct to array for storage
subjectStruct := models.SubjectField{
    CaseID:   "CASE2025-0001",
    DrugName: "Product A",
}
subjectArray := models.ConvertSubjectToArray(subjectStruct)
// Result: [{"case_id":"CASE2025-0001"}, {"drug_name":"Product A"}]

// Convert array back to struct for use in code
subjectStruct = models.ConvertArrayToSubject(subjectArray)
// Result: SubjectField{CaseID: "CASE2025-0001", DrugName: "Product A"}
```

### 3. Updated Email Sender

**File: `email/sender..go`**

**Before:**
```go
sentEmail := &models.SentEmail{
    Subject:   subjectData,  // Stored as object
    EmailBody: bodyData,     // Stored as object
}
```

**After:**
```go
sentEmail := &models.SentEmail{
    Subject:   models.ConvertSubjectToArray(subjectData),  // Convert to array
    EmailBody: models.ConvertEmailBodyToArray(bodyData),   // Convert to array
}
```

### 4. Updated Webhook Handler

**File: `webhook/handler.go`**

When reading sent emails for thread matching:

**Before:**
```go
sentSubjectText := w.buildSubjectText(sentEmail.Subject)  // Error: Subject is now array
```

**After:**
```go
// Convert array back to struct for processing
subjectStruct := models.ConvertArrayToSubject(sentEmail.Subject)
sentSubjectText := w.buildSubjectText(subjectStruct)
```

### 5. Migrated Existing Data

**Script: `migrate-sent-emails-to-array.sh`**

Created and ran migration script that:
- Found all sent_emails with object format
- Converted each field to array of single-key objects
- Updated all documents in place

**Migration Results:**
```
✅ Updated 1 sent email(s)
  - CASE2025-0001: 2 subject fields, 1 body fields converted
```

---

## Full Schema Format

### Complete sent_emails Document

```json
{
  "case_id": "CASE2025-0001",
  "message_id": "OUT-<mailserver-id>",
  "sender_email": "reports@100mslabs.com",
  "receiver_emails": ["ksushantvmc@gmail.com"],
  "subject": [
    {"case_id": "CASE2025-0001"},
    {"patient_id": "PAT12345"},
    {"drug_id": "DRG987"},
    {"drug_name": "Product A"},
    {"adverse_event_category": "moderate"}
  ],
  "email_body": [
    {"reporter_name": "John Doe"},
    {"reporter_email": "john.doe@example.com"},
    {"reporter_role": "Physician"},
    {"reporter_qualification": "MBBS"},
    {"reporter_address": "123 Medical St"},
    {"reporter_phone": "+91XXXXXXXXXX"},
    {"patient_full_name": "Jane Smith"},
    {"patient_initials": "J.S."},
    {"patient_dob": "1990-05-12"},
    {"patient_gender": "female"},
    {"manufacturer_may_contact": "yes"},
    {"product_name": "Product A"},
    {"product_strength_and_form": "50mg, tablet"},
    {"route_of_administration": "oral"},
    {"program_name": "Program X"},
    {"lot_batch_number": "L1234"},
    {"expiration_date": "2026-03-31"}
  ],
  "timestamp": "2025-10-15T10:30:00Z",
  "headers": {},
  "thread_metadata": null
}
```

---

## Benefits of Array Format

### 1. **Flexible Field Ordering**
```json
// Fields can be in any order
[{"drug_name": "Product A"}, {"case_id": "CASE2025-0001"}]
```

### 2. **Easy Parsing**
```javascript
// Iterate through array
subject.forEach(field => {
    const key = Object.keys(field)[0];
    const value = field[key];
    console.log(`${key}: ${value}`);
});
```

### 3. **Dynamic Fields**
```json
// Easy to add/remove fields without schema changes
[{"case_id": "..."}, {"custom_field": "custom_value"}]
```

### 4. **Database Queries**
```javascript
// Query by specific field in array
db.sent_emails.find({
    "subject": {$elemMatch: {"case_id": "CASE2025-0001"}}
})
```

---

## Code Usage Examples

### Sending Email with Structured Data

```go
// Create structured data
subjectData := models.SubjectField{
    CaseID:                "CASE2025-0001",
    PatientID:             "PAT12345",
    DrugName:              "Product A",
    AdverseEventCategory:  "moderate",
}

bodyData := models.EmailBodyField{
    ReporterName:  "John Doe",
    ReporterEmail: "john@example.com",
    PatientFullName: "Jane Smith",
    ProductName: "Product A",
}

// Send email - conversion to array happens automatically
sender.SendStructuredEmail("recipient@example.com", subjectData, bodyData)

// Saved to MongoDB as:
// subject: [{"case_id":"..."}, {"patient_id":"..."}, {"drug_name":"..."}, ...]
// email_body: [{"reporter_name":"..."}, {"reporter_email":"..."}, ...]
```

### Reading Sent Email from Database

```go
// Query sent email from database
sentEmail, err := database.FindSentEmailByCaseID("CASE2025-0001")

// sentEmail.Subject is []map[string]string (array format)
// Convert to struct for easy access
subjectStruct := models.ConvertArrayToSubject(sentEmail.Subject)

// Now access fields normally
fmt.Println(subjectStruct.CaseID)    // "CASE2025-0001"
fmt.Println(subjectStruct.DrugName)  // "Product A"
```

### Thread Matching with Array Format

```go
// In webhook handler, when matching threads
for _, sentEmail := range recentSentEmails {
    // Convert array to struct for processing
    subjectStruct := models.ConvertArrayToSubject(sentEmail.Subject)

    // Use struct for comparison
    if subjectStruct.CaseID == extractedCaseID {
        return &sentEmail.CaseID, true
    }
}
```

---

## Verification

### Check Database Format

```bash
mongosh ae_email_poc --eval 'db.sent_emails.findOne()'
```

**Expected Output:**
```json
{
  "_id": ObjectId("..."),
  "case_id": "CASE2025-0001",
  "subject": [
    { "case_id": "CASE2025-0001" },
    { "drug_name": "General Report" }
  ],
  "email_body": [
    { "reporter_email": "reports@100mslabs.com" }
  ]
}
```

### Query by Subject Field

```javascript
// Find all emails for case CASE2025-0001
db.sent_emails.find({
    "subject": {$elemMatch: {"case_id": "CASE2025-0001"}}
})

// Find all emails mentioning specific drug
db.sent_emails.find({
    "subject": {$elemMatch: {"drug_name": "Product A"}}
})

// Count fields in subject
db.sent_emails.aggregate([
    {$project: {
        case_id: 1,
        subject_field_count: {$size: "$subject"},
        body_field_count: {$size: "$email_body"}
    }}
])
```

---

## Testing

### Test 1: Send New Email

```bash
# Start server
./start.sh

# Send test email (will use new array format)
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{"subject":"Test Array Format","body":"Testing new schema"}'

# Check database
mongosh ae_email_poc --eval 'db.sent_emails.find().sort({timestamp:-1}).limit(1).pretty()'
```

**Expected:** `subject` and `email_body` are arrays

### Test 2: Thread Matching Still Works

```bash
# 1. Send email (creates CASE2025-XXXX)
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{"subject":"Patient Report","body":"Test"}'

# 2. Reply from Gmail

# 3. Check logs - should see successful thread matching
# "✓ Found case_id in subject: CASE2025-XXXX"

# 4. Verify received email linked correctly
curl http://localhost:8080/api/case/CASE2025-XXXX | jq
```

**Expected:** Thread matching works correctly despite array format

---

## Backward Compatibility

**✅ Old data migrated:** Existing sent_emails converted to array format
**✅ Code compatibility:** Helper functions allow code to use structs internally
**✅ API unchanged:** REST API endpoints work exactly the same
**✅ Thread matching works:** Email threading algorithm unchanged

---

## Files Modified

1. **models/sent_email.go**
   - Changed Subject and EmailBody types to []map[string]string
   - Added 4 conversion helper functions

2. **email/sender..go**
   - Updated SendStructuredEmail to convert structs to arrays
   - Updated SendEmail to convert structs to arrays

3. **webhook/handler.go**
   - Updated fuzzy matching to convert arrays back to structs

4. **migrate-sent-emails-to-array.sh** (NEW)
   - Script to migrate existing data to array format

---

## Summary

### What Changed:
- ✅ `subject` changed from object → array of single-key objects
- ✅ `email_body` changed from object → array of single-key objects
- ✅ Added conversion helper functions
- ✅ Migrated 1 existing document to new format

### What Stayed the Same:
- ✅ SubjectField and EmailBodyField structs still used in code
- ✅ Thread matching algorithm unchanged
- ✅ API endpoints unchanged
- ✅ Email sending functionality unchanged

### Result:
- ✅ Database format matches requested schema
- ✅ Code internally still uses convenient struct format
- ✅ Best of both worlds: flexible storage + easy coding

---

**Date:** 2025-10-19
**Version:** 3.1
**Status:** ✅ Complete - Array Schema Implemented
