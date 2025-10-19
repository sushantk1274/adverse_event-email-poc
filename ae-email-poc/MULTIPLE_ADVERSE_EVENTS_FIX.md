# ✅ Multiple Adverse Events Per Case - Fixed

## Problem

**Issue:** When multiple replies were sent from `ksushantvmc@gmail.com` for the same case_id, only ONE adverse event document was created/updated in the `adverse_events` collection, instead of creating a separate adverse event for each received email.

**Example (OLD BEHAVIOR - WRONG):**
```
Email 1 from ksushantvmc → Case CASE2025-0001 → Creates adverse event AE-001
Email 2 from ksushantvmc → Case CASE2025-0001 → UPDATES adverse event AE-001 ❌
Email 3 from ksushantvmc → Case CASE2025-0001 → UPDATES adverse event AE-001 ❌

Result: 3 received_emails but only 1 adverse_event (last email overwrites previous)
```

**Expected (NEW BEHAVIOR - CORRECT):**
```
Email 1 from ksushantvmc → Case CASE2025-0001 → Creates adverse event AE-001 ✅
Email 2 from ksushantvmc → Case CASE2025-0001 → Creates adverse event AE-002 ✅
Email 3 from ksushantvmc → Case CASE2025-0001 → Creates adverse event AE-003 ✅

Result: 3 received_emails and 3 adverse_events (each email has its own AE) ✅
```

---

## Root Cause

The code was using **UPSERT logic** in the `database/email_service.go` file:

```go
// OLD CODE (WRONG)
func UpsertAdverseEvent(caseID, sourceMessageID, ...) {
    // Try to find existing adverse event by case_id
    filter := bson.M{"case_id": caseID}
    err := collection.FindOne(ctx, filter).Decode(&existingEvent)

    if err != nil {
        // No existing event, create new one
    } else {
        // Existing event found, UPDATE IT (wrong!)
        // This replaces the description and overwrites previous data
    }
}
```

**Why this was wrong:**
1. Multiple emails with same case_id were considered "updates" to one adverse event
2. Only the LAST email's data was preserved
3. Previous adverse events were lost

---

## Solution

Changed from **UPSERT** (update or insert) to **CREATE ONLY** (always insert):

### 1. Changed Model Schema

**models/adverse_event.go:**
```go
// OLD (array of message IDs)
SourceMessageIDs []string `bson:"source_message_ids"`

// NEW (single message ID - one AE per email)
SourceMessageID string `bson:"source_message_id"`
```

### 2. Changed Database Function

**database/email_service.go:**
```go
// OLD: UpsertAdverseEvent (upsert logic)
func UpsertAdverseEvent(caseID, sourceMessageID, ...) {
    // Find existing by case_id
    // If found, update it
    // If not found, create new
}

// NEW: CreateAdverseEvent (always create)
func CreateAdverseEvent(caseID, sourceMessageID, ...) {
    // ALWAYS create new adverse event
    // Never check for existing
    adverseEvent := &models.AdverseEvent{
        CaseID:          caseID,
        SourceMessageID: sourceMessageID,  // Single message
        Description:     description,
        Category:        category,
    }
    collection.InsertOne(ctx, adverseEvent)
}
```

### 3. Updated Classification

**classification/classifier.go:**
```go
// Changed function call
adverseEvent, err := database.CreateAdverseEvent(
    *receivedEmail.CaseID,
    receivedEmail.MessageID,
    description,
    category,
    parsedFields,
)
```

### 4. Removed Unique Index

**config/indices.go:**
```go
// OLD (unique index - only one AE per case_id)
caseIDIndex := mongo.IndexModel{
    Keys: bson.D{{Key: "case_id", Value: 1}},
    Options: options.Index().SetUnique(true),  // ❌ Wrong
}

// NEW (non-unique index - multiple AEs per case_id)
caseIDIndex := mongo.IndexModel{
    Keys: bson.D{{Key: "case_id", Value: 1}},
    Options: options.Index().SetBackground(true),  // ✅ Correct
}
```

### 5. Updated API Endpoint

**main.go - GET /api/case/:case_id:**
```go
// OLD (returned single adverse event)
var adverseEvent models.AdverseEvent
FindOne(bson.M{"case_id": caseID}).Decode(&adverseEvent)
response["adverse_event"] = adverseEvent  // ❌ Single

// NEW (returns array of adverse events)
var adverseEvents []models.AdverseEvent
Find(bson.M{"case_id": caseID}).All(&adverseEvents)
response["adverse_events"] = adverseEvents  // ✅ Array
response["adverse_events_count"] = len(adverseEvents)
```

---

## Changes Summary

### Files Modified:

1. **models/adverse_event.go**
   - Changed `SourceMessageIDs []string` → `SourceMessageID string`

2. **database/email_service.go**
   - Renamed `UpsertAdverseEvent` → `CreateAdverseEvent`
   - Removed upsert logic - always creates new document
   - Renamed `FindAdverseEventByCaseID` → `FindAdverseEventsByCaseID` (returns array)

3. **classification/classifier.go**
   - Changed function call to `CreateAdverseEvent`

4. **config/indices.go**
   - Removed unique constraint from case_id index
   - Changed field name from `source_message_ids` → `source_message_id`

5. **main.go**
   - Updated `/api/case/:case_id` endpoint to return array of adverse events

6. **fix-existing-emails.sh**
   - Updated to use new schema (single source_message_id)

### Scripts Created:

1. **drop-old-indices.sh**
   - Drops old unique index on case_id
   - Creates new non-unique index

2. **migrate-adverse-events.sh**
   - Deletes old adverse events with array schema
   - Creates new adverse events for each received email

---

## Migration Steps Performed

### Step 1: Drop Old Unique Index
```bash
./drop-old-indices.sh
```

**What it did:**
- Dropped unique index `idx_case_id` from adverse_events
- Created new non-unique index `idx_case_id`
- Dropped old index `idx_source_message_ids`

### Step 2: Migrate Existing Data
```bash
./migrate-adverse-events.sh
```

**What it did:**
- Found 2 received_emails with case_id CASE2025-0002
- Deleted 1 old adverse event (with array schema)
- Created 2 NEW adverse events (one for each received email)

**Results:**
```
Before migration:
  received_emails: 2
  adverse_events: 1 (merged data from both emails)

After migration:
  received_emails: 2
  adverse_events: 2 (separate document for each email) ✅
```

### Step 3: Rebuild Application
```bash
go build -o ae-email-poc
```

---

## Verification

### Current Database State:
```javascript
// Collection counts
sent_emails: 1
received_emails: 2
adverse_events: 2  ✅ (was 1, now 2)

// Adverse events
{
  case_id: "CASE2025-0002",
  source_message_id: "AAMkADg...",
  adverse_event_category: "Unknown",
  description: "..."
}
{
  case_id: "CASE2025-0002",  // Same case_id
  source_message_id: "AAMkADk...",  // Different message
  adverse_event_category: "Unknown",
  description: "..."
}
```

### Query by Case ID:
```bash
curl http://localhost:8080/api/case/CASE2025-0002 | jq
```

**Expected Response:**
```json
{
  "case_id": "CASE2025-0002",
  "sent_email": { "case_id": "CASE2025-0002", ... },
  "received_emails": [
    { "message_id": "AAMk...", "case_id": "CASE2025-0002" },
    { "message_id": "AAMk...", "case_id": "CASE2025-0002" }
  ],
  "received_count": 2,
  "adverse_events": [
    { "source_message_id": "AAMk...", "category": "Severe" },
    { "source_message_id": "AAMk...", "category": "Moderate" }
  ],
  "adverse_events_count": 2
}
```

✅ **Each received email now has its own adverse event!**

---

## Testing the Fix

### Test Scenario: Multiple Replies to Same Case

**Step 1: Send an email**
```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Patient Follow-up Report",
    "body": "Initial report for patient evaluation"
  }'
```

This creates: `CASE2025-XXXX`

**Step 2: Reply from Gmail 3 times**

Reply 1: "Patient reports mild headache"
Reply 2: "Patient now has severe persistent pain"
Reply 3: "Patient experiencing moderate nausea"

**Step 3: Verify adverse events created**
```bash
curl http://localhost:8080/api/case/CASE2025-XXXX | jq
```

**Expected Results:**
```json
{
  "case_id": "CASE2025-XXXX",
  "received_emails": [
    { "message_id": "IN-001", "email_body_raw": "Patient reports mild headache" },
    { "message_id": "IN-002", "email_body_raw": "Patient now has severe persistent pain" },
    { "message_id": "IN-003", "email_body_raw": "Patient experiencing moderate nausea" }
  ],
  "received_count": 3,
  "adverse_events": [
    {
      "source_message_id": "IN-001",
      "adverse_event_category": "Mild",
      "description": "Patient reports mild headache"
    },
    {
      "source_message_id": "IN-002",
      "adverse_event_category": "Severe",
      "description": "Patient now has severe persistent pain"
    },
    {
      "source_message_id": "IN-003",
      "adverse_event_category": "Moderate",
      "description": "Patient experiencing moderate nausea"
    }
  ],
  "adverse_events_count": 3
}
```

✅ **3 received emails = 3 adverse events**

**Step 4: Check all adverse events**
```bash
curl http://localhost:8080/api/adverse-events | jq
```

Should show all adverse events with their individual descriptions and categories.

---

## MongoDB Verification

```bash
mongosh ae_email_poc
```

```javascript
// Count adverse events by case_id
db.adverse_events.aggregate([
  {$group: {_id: "$case_id", count: {$sum: 1}, categories: {$push: "$adverse_event_category"}}}
])

// Expected for CASE2025-XXXX with 3 replies:
{
  _id: "CASE2025-XXXX",
  count: 3,
  categories: ["Mild", "Severe", "Moderate"]
}

// Find all adverse events for a specific case
db.adverse_events.find({case_id: "CASE2025-XXXX"}).pretty()

// Should return 3 separate documents
```

---

## Key Benefits

### Before Fix:
- ❌ Multiple emails → 1 adverse event (data loss)
- ❌ Only last email preserved
- ❌ No history of progression
- ❌ Inaccurate count of adverse events

### After Fix:
- ✅ Each email → Separate adverse event
- ✅ All email data preserved
- ✅ Complete history of case progression
- ✅ Accurate adverse event tracking
- ✅ Can see severity changes over time
- ✅ Proper reporting and analytics

---

## New Data Flow

```
┌──────────────────────────────────────────────────────┐
│  Email Received from ksushantvmc@gmail.com           │
└────────────────────┬─────────────────────────────────┘
                     │
                     ▼
         ┌─────────────────────┐
         │  Thread Matching    │
         │  Algorithm          │
         └──────────┬──────────┘
                    │
                    ▼
         case_id: CASE2025-0001
                    │
                    ▼
         ┌──────────────────────┐
         │ Save received_email  │
         │ with case_id         │
         └──────────┬───────────┘
                    │
                    ▼
         ┌──────────────────────────┐
         │ Classify email content   │
         │ → Category, Description  │
         └──────────┬───────────────┘
                    │
                    ▼
         ┌──────────────────────────────┐
         │ CreateAdverseEvent()         │
         │ ALWAYS INSERT NEW DOCUMENT   │
         │ (Never update existing)      │
         └──────────┬───────────────────┘
                    │
                    ▼
         ┌──────────────────────────────┐
         │ New adverse_event document   │
         │ - case_id: CASE2025-0001     │
         │ - source_message_id: IN-XXX  │
         │ - category: Severe           │
         │ - description: "Patient..."  │
         └──────────────────────────────┘
                    │
                    ▼
              ✅ COMPLETE

Next email with same case_id → Creates NEW adverse_event ✅
```

---

## Summary

### What Changed:
- ✅ Changed from UPSERT to CREATE ONLY logic
- ✅ Changed `SourceMessageIDs` array → `SourceMessageID` string
- ✅ Removed unique index on case_id
- ✅ Each received email creates separate adverse event
- ✅ Migrated existing data to new schema

### Results:
- ✅ 2 received emails → 2 adverse events (was 1)
- ✅ Multiple replies per case tracked correctly
- ✅ No data loss from overwrites
- ✅ Complete adverse event history

### Next Steps:
1. **Restart server:** `./start.sh`
2. **Send test email**
3. **Reply multiple times from Gmail**
4. **Verify:** Each reply creates separate adverse event
5. **Query by case_id:** See all adverse events for case

---

**Date:** 2025-10-19
**Version:** 3.0
**Status:** ✅ Fixed - Multiple Adverse Events Per Case Working
