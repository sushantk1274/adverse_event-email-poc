# AE Email POC - Complete Setup & Testing Guide

## Table of Contents
1. [Prerequisites](#prerequisites)
2. [Initial Setup](#initial-setup)
3. [Starting the System](#starting-the-system)
4. [Testing Each Feature](#testing-each-feature)
5. [Thread Matching Scenarios](#thread-matching-scenarios)
6. [MongoDB Verification](#mongodb-verification)
7. [Troubleshooting](#troubleshooting)

---

## Prerequisites

### 1. Check Installed Software

```bash
# Check Go installation (requires Go 1.19+)
go version

# Check MongoDB installation
mongod --version

# Check if MongoDB is running
mongo --eval "db.stats()" # or: mongosh --eval "db.stats()"
```

### 2. Environment Variables

Verify your `.env` file exists with all required variables:

```bash
cat .env
```



# Email Configuration
MAILBOX=reports@100mslabs.com
RECEIVER_EMAIL=ksushantvmc@gmail.com
CLIENT_STATE=secret-webhook-validation-token-xyz-12345

# Server
PORT=8080

# MongoDB
MONGO_URI=mongodb://localhost:27017
MONGO_DB_NAME=ae_email_poc
```

### 3. Verify Microsoft Graph API Permissions

Your Azure AD app needs these permissions:
- `Mail.Send` - Send emails
- `Mail.Read` - Read emails
- `Mail.ReadWrite` - Full email access
- `MailboxSettings.Read` - Read mailbox settings

---

## Initial Setup

### Step 1: Clean Database (Optional - Fresh Start)

```bash
# Connect to MongoDB
mongosh

# Switch to database
use ae_email_poc

# Drop collections for fresh start
db.sent_emails.drop()
db.received_emails.drop()
db.adverse_events.drop()

# Verify empty
db.getCollectionNames()

# Exit
exit
```

### Step 2: Install Dependencies

```bash
cd /Users/100ms/Downloads/ae-email-poc

# Download all Go dependencies
go mod download

# Verify no errors
go mod verify
```

### Step 3: Run Unit Tests

```bash
# Test utilities (should see 100% pass)
go test ./utils/ -v

# Expected output:
# PASS: TestExtractCaseIDFromSubject
# PASS: TestNormalizeSubject
# PASS: TestGenerateCaseID
# PASS: TestGenerateMessageID
# PASS: TestIsValidCaseIDFormat
# ok  	ae-email-poc/utils	0.510s
```

### Step 4: Build the Application

```bash
# Build to verify no compilation errors
go build -o ae-email-poc

# Check binary created
ls -lh ae-email-poc
```

---

## Starting the System

### Method 1: Run Directly

```bash
# Run from source
go run main.go
```

### Method 2: Run Compiled Binary

```bash
# Run binary
./ae-email-poc
```

### Expected Startup Sequence

You should see:

```
==============================================
AE Email POC - Configuration
==============================================
FROM (Mailbox):     reports@100mslabs.com
TO (Receiver):      ksushantvmc@gmail.com
Tenant ID:          f3c16113-1579-4ebd-8993-764ad7e2666c
Port:               8080
MongoDB URI:        mongodb://localhost:27017
MongoDB Database:   ae_email_poc
==============================================
Connecting to MongoDB...
✓ Connected to MongoDB
📊 Creating database indices...
  Creating indices for sent_emails collection...
  ✓ sent_emails indices created
  Creating indices for received_emails collection...
  ✓ received_emails indices created
  Creating indices for adverse_events collection...
  ✓ adverse_events indices created
✅ All database indices created successfully
Testing authentication with Microsoft Graph API...
✓ Authentication successful! Token: eyJ0eXAiOiJKV1QiLCJ...
==============================================
Sending test email to ksushantvmc@gmail.com...
✓ Test email sent successfully!
  Check Gmail inbox: ksushantvmc@gmail.com
  You should receive an email from: reports@100mslabs.com
==============================================
Setting up HTTP server...
==============================================
HTTP Server Starting...
==============================================
Server URL: http://localhost:8080
Endpoints:
  GET  /              - API documentation
  GET  /health        - Health check
  POST /api/send-email - Send email to ksushantvmc@gmail.com
  POST /webhooks/email - Receive webhook notifications
==============================================
✓ Server is ready! Listening on port 8080
==============================================
```

✅ **Success Indicators:**
- MongoDB connection successful
- All indices created
- Authentication token received
- Test email sent
- Server listening on port 8080

⚠️ **If You See Errors:**
- MongoDB connection failed → Start MongoDB: `brew services start mongodb-community` or `sudo systemctl start mongod`
- Authentication failed → Check Azure AD credentials in `.env`
- Test email failed → Check mailbox permissions

---

## Testing Each Feature

### Test 1: Health Check

**Purpose:** Verify server is running

```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "ok",
  "from": "reports@100mslabs.com",
  "to": "ksushantvmc@gmail.com",
  "webhook": "/webhooks/email",
  "api": "/api/send-email",
  "description": "AE Email POC System"
}
```

✅ **Pass:** Status 200, all fields present

---

### Test 2: API Documentation

**Purpose:** View all available endpoints

```bash
curl http://localhost:8080/
```

**Expected Response:**
```json
{
  "service": "AE Email POC System",
  "version": "2.0",
  "endpoints": {
    "GET /health": "Health check",
    "POST /api/send-email": "Send email (body: {subject, body})",
    "POST /webhooks/email": "Webhook for Microsoft Graph notifications",
    "GET /api/sent-emails": "List all sent emails",
    "GET /api/received-emails": "List all received emails",
    "GET /api/adverse-events": "List all adverse events",
    "GET /api/cases": "List all case IDs",
    "GET /api/case/:case_id": "Get all data for a specific case"
  },
  "features": [
    "Case-based email threading",
    "Automatic case_id extraction from subject",
    "Header-based thread matching (in-reply-to, references)",
    "Fuzzy subject matching fallback",
    "Adverse event classification",
    "MongoDB persistence with indices"
  ]
}
```

✅ **Pass:** Version 2.0, 8 endpoints listed, 6 features

---

### Test 3: Send Simple Email (Legacy Method)

**Purpose:** Test backward-compatible email sending

```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Test Simple Email",
    "body": "<h1>This is a test email</h1><p>Testing the system!</p>"
  }'
```

**Expected Response:**
```json
{
  "message": "Email sent successfully",
  "from": "reports@100mslabs.com",
  "to": "ksushantvmc@gmail.com",
  "subject": "Test Simple Email"
}
```

**What Happens:**
1. System auto-generates a `case_id` (e.g., CASE2025-0001)
2. Sends email via Microsoft Graph API
3. Saves to `sent_emails` collection with structured data
4. Email appears in Gmail inbox

**Verify in Gmail:**
- Check `ksushantvmc@gmail.com` inbox
- Should receive email from `reports@100mslabs.com`
- Subject: "Test Simple Email"

**Verify in MongoDB:**
```bash
mongosh ae_email_poc --eval 'db.sent_emails.find().sort({timestamp:-1}).limit(1).pretty()'
```

**Expected MongoDB Document:**
```javascript
{
  "_id": ObjectId("..."),
  "case_id": "CASE2025-0001",
  "message_id": "OUT-1731234567890",
  "sender_email": "reports@100mslabs.com",
  "receiver_emails": ["ksushantvmc@gmail.com"],
  "subject": {
    "case_id": "CASE2025-0001",
    "drug_name": "General Report"
  },
  "email_body": {
    "reporter_email": "reports@100mslabs.com"
  },
  "timestamp": ISODate("2025-10-18T...")
}
```

✅ **Pass:** Email received in Gmail, saved in MongoDB with case_id

---

### Test 4: Query Sent Emails

**Purpose:** Verify sent emails are stored correctly

```bash
curl http://localhost:8080/api/sent-emails
```

**Expected Response:**
```json
{
  "count": 2,
  "emails": [
    {
      "id": "...",
      "case_id": "CASE2025-0001",
      "message_id": "OUT-1731234567890",
      "sender_email": "reports@100mslabs.com",
      "receiver_emails": ["ksushantvmc@gmail.com"],
      "subject": {
        "case_id": "CASE2025-0001",
        "drug_name": "General Report"
      },
      "email_body": {
        "reporter_email": "reports@100mslabs.com"
      },
      "timestamp": "2025-10-18T..."
    },
    // ... test email from startup
  ]
}
```

✅ **Pass:** At least 2 emails (startup test + your test), sorted by timestamp descending

---

### Test 5: Reply to Email (Thread Matching)

**Purpose:** Test automatic thread matching

**Steps:**

1. **Check your Gmail** (`ksushantvmc@gmail.com`)
2. **Find the email** with subject "Test Simple Email"
3. **Reply to it** with text: "This is my reply to test thread matching"
4. **Wait 5-10 seconds** for webhook to trigger

**What Happens Behind the Scenes:**

```
Gmail sends reply
   ↓
Microsoft Graph detects new email
   ↓
Webhook notification sent to http://localhost:8080/webhooks/email
   ↓
System receives messageID
   ↓
Fetches full email + headers
   ↓
Thread matching algorithm runs:
  1. Check subject for CASE2025-0001 ✓
  2. Extract case_id
  3. Save received_email with case_id
  4. Classify email → create/update adverse_event
   ↓
Complete!
```

**Check Server Logs:**

You should see output like:
```
📧 New email received! Message ID: AAMkADg...
🔍 Starting thread matching algorithm...
✓ Found case_id in subject: CASE2025-0001
✅ Received email saved to database: message_id=IN-AAMkADg..., case_id=CASE2025-0001, thread_matched=true
🔍 Classifying email: IN-AAMkADg... (case_id: CASE2025-0001)
📊 Classification Result: Category=Unknown
✅ Adverse event saved: Unknown (case_id: CASE2025-0001, AE ID: AE-1731234567890)
🎉 Email processing complete for case_id: CASE2025-0001
```

**Verify Received Email:**
```bash
curl http://localhost:8080/api/received-emails
```

**Expected Response:**
```json
{
  "count": 1,
  "emails": [
    {
      "id": "...",
      "case_id": "CASE2025-0001",
      "message_id": "IN-AAMkADg...",
      "sender_email": "ksushantvmc@gmail.com",
      "receiver_emails": ["reports@100mslabs.com"],
      "subject_raw": "Re: Test Simple Email",
      "subject_parsed": {
        "case_id": "CASE2025-0001"
      },
      "email_body_raw": "This is my reply to test thread matching",
      "timestamp": "2025-10-18T...",
      "headers": {
        "in_reply_to": "<...>",
        "references": ["<...>"]
      },
      "thread_matched": true
    }
  ]
}
```

✅ **Pass:** Received email has matching `case_id`, `thread_matched = true`

---

### Test 6: Query Adverse Events

**Purpose:** Verify adverse event was created from received email

```bash
curl http://localhost:8080/api/adverse-events
```

**Expected Response:**
```json
{
  "count": 1,
  "events": [
    {
      "id": "...",
      "case_id": "CASE2025-0001",
      "adverse_event_id": "AE-1731234567890",
      "source_message_ids": ["IN-AAMkADg..."],
      "description": "This is my reply to test thread matching",
      "adverse_event_category": "Unknown",
      "parsed_fields": {},
      "timestamp": "2025-10-18T..."
    }
  ]
}
```

✅ **Pass:** One adverse event linked to CASE2025-0001

---

### Test 7: Query by Case ID

**Purpose:** Get complete case data in one request

```bash
curl http://localhost:8080/api/case/CASE2025-0001
```

**Expected Response:**
```json
{
  "case_id": "CASE2025-0001",
  "sent_email": {
    // Original sent email
    "case_id": "CASE2025-0001",
    "subject": { "case_id": "CASE2025-0001", "drug_name": "General Report" },
    "message_id": "OUT-1731234567890",
    "sender_email": "reports@100mslabs.com"
  },
  "received_emails": [
    {
      // Reply email
      "case_id": "CASE2025-0001",
      "message_id": "IN-AAMkADg...",
      "sender_email": "ksushantvmc@gmail.com",
      "subject_raw": "Re: Test Simple Email",
      "thread_matched": true
    }
  ],
  "received_count": 1,
  "adverse_event": {
    // Classified adverse event
    "case_id": "CASE2025-0001",
    "adverse_event_id": "AE-1731234567890",
    "adverse_event_category": "Unknown",
    "description": "This is my reply to test thread matching"
  }
}
```

✅ **Pass:** Complete case data with sent email, received email(s), and adverse event

---

### Test 8: List All Cases

**Purpose:** Get all case IDs in the system

```bash
curl http://localhost:8080/api/cases
```

**Expected Response:**
```json
{
  "count": 1,
  "cases": [
    "CASE2025-0001"
  ]
}
```

✅ **Pass:** All case IDs listed

---

## Thread Matching Scenarios

### Scenario A: Case ID in Subject (Direct Match)

**Test:**
```bash
# Send email with case_id in subject
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "[CASE2025-9999] Patient Follow-up",
    "body": "Please provide follow-up information"
  }'
```

**Then:** Reply to this email from Gmail

**Expected Behavior:**
- System extracts `CASE2025-9999` from subject
- Reply is linked to `CASE2025-9999`
- `thread_matched = true`

**Verify:**
```bash
curl http://localhost:8080/api/case/CASE2025-9999
```

Should show sent email + received reply(s) + adverse event

✅ **Pass:** Reply automatically linked via case_id in subject

---

### Scenario B: Header-Based Match

**Test:** Reply to any previous email

**Expected Behavior:**
- System checks `in-reply-to` header
- Finds original message
- Extracts case_id from original
- Links reply to same case_id

**Verify Server Logs:**
```
🔍 Starting thread matching algorithm...
✓ Found case_id in subject: CASE2025-XXXX
```

OR

```
🔍 Starting thread matching algorithm...
⚬ No case_id found in subject, checking headers...
⚬ Checking in-reply-to header: <...>
✓ Found case_id via references: CASE2025-XXXX
```

✅ **Pass:** System uses headers to match thread

---

### Scenario C: Fuzzy Subject Match

**Test:**

1. Send email: "Patient ABC Follow-up Request"
2. Reply with subject: "Re: Re: Re: Patient ABC Follow-up Request"

**Expected Behavior:**
- System normalizes both subjects (removes Re:, lowercase)
- Finds match: "patient abc follow-up request"
- Links to same case_id

**Verify Server Logs:**
```
🔍 Starting thread matching algorithm...
⚬ No case_id found in subject, checking headers...
⚬ No matches in headers, attempting fuzzy subject matching...
⚬ Normalized subject: patient abc follow-up request
✓ Fuzzy match found with sent email case_id: CASE2025-XXXX
```

✅ **Pass:** Fuzzy matching works for threads without case_id

---

### Scenario D: No Match (Manual Triage)

**Test:** Send a brand new email directly to `reports@100mslabs.com` from a different account

**Expected Behavior:**
- System cannot find match
- Saves with `case_id = null`
- Flags `thread_matched = false`

**Verify Server Logs:**
```
🔍 Starting thread matching algorithm...
⚬ No case_id found in subject, checking headers...
⚬ No matches in headers, attempting fuzzy subject matching...
⚠️  No matches found - email will require manual triage
⚠️  Email saved without case_id - requires manual triage: message_id=IN-XXX
```

**Query Unmatched Emails:**
```bash
curl http://localhost:8080/api/received-emails | jq '.emails[] | select(.case_id == null)'
```

✅ **Pass:** Unmatched emails flagged for manual review

---

## MongoDB Verification

### Connect to MongoDB

```bash
mongosh ae_email_poc
```

### View Collections

```javascript
// List all collections
db.getCollectionNames()
// Output: ["adverse_events", "received_emails", "sent_emails"]

// Count documents
db.sent_emails.countDocuments()
db.received_emails.countDocuments()
db.adverse_events.countDocuments()
```

### View Indices

```javascript
// Sent emails indices
db.sent_emails.getIndexes()
// Should see: _id, case_id, message_id (unique), timestamp

// Received emails indices
db.received_emails.getIndexes()
// Should see: _id, case_id, message_id (unique), timestamp, headers.in_reply_to, thread_matched

// Adverse events indices
db.adverse_events.getIndexes()
// Should see: _id, case_id (unique), adverse_event_category, timestamp, source_message_ids
```

### Query Examples

```javascript
// Find all emails for a case
db.sent_emails.find({ "case_id": "CASE2025-0001" }).pretty()
db.received_emails.find({ "case_id": "CASE2025-0001" }).pretty()
db.adverse_events.find({ "case_id": "CASE2025-0001" }).pretty()

// Find unmatched emails
db.received_emails.find({ "case_id": null, "thread_matched": false }).pretty()

// Find emails by severity
db.adverse_events.find({ "adverse_event_category": "Severe" }).pretty()

// Recent emails (last 24 hours)
const yesterday = new Date(Date.now() - 24*60*60*1000)
db.received_emails.find({ "timestamp": { "$gte": yesterday } }).pretty()

// Count by category
db.adverse_events.aggregate([
  { $group: { _id: "$adverse_event_category", count: { $sum: 1 } } }
])
```

---

## Advanced Testing Scenarios

### Test Classification Categories

Send emails with keywords to test classification:

**Mild:**
```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Minor Side Effect Report",
    "body": "Patient experienced mild headache and slight tiredness after taking medication."
  }'
```

Reply with similar content → Should classify as "Mild"

**Moderate:**
```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Patient Adverse Reaction",
    "body": "Patient reports moderate nausea, vomiting, and dizziness after treatment."
  }'
```

Reply → Should classify as "Moderate"

**Severe:**
```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Serious Adverse Event",
    "body": "Patient experiencing severe persistent pain, unable to function normally."
  }'
```

Reply → Should classify as "Severe"

**Critical:**
```bash
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "URGENT: Critical Patient Condition",
    "body": "Patient hospitalized due to life-threatening condition and seizure."
  }'
```

Reply → Should classify as "Critical"

**Verify Classification:**
```bash
curl http://localhost:8080/api/adverse-events | jq '.events[] | {case_id, category: .adverse_event_category, description}'
```

---

### Test Multiple Replies to Same Case

**Purpose:** Verify adverse event updates with multiple messages

1. Send email (creates CASE2025-XXXX)
2. Reply #1 from Gmail
3. Reply #2 from Gmail
4. Reply #3 from Gmail

**Expected Behavior:**
- All 3 replies link to same case_id
- One adverse event with 3 source_message_ids
- Description updates with latest reply

**Verify:**
```bash
curl http://localhost:8080/api/case/CASE2025-XXXX
```

Should show:
- 1 sent email
- 3 received emails
- 1 adverse event with `source_message_ids: ["IN-1", "IN-2", "IN-3"]`

✅ **Pass:** Multiple replies update same adverse event

---

## Troubleshooting

### Issue: MongoDB Connection Failed

**Error:** `MongoDB connection failed: connection refused`

**Solution:**
```bash
# Start MongoDB
brew services start mongodb-community  # macOS
# OR
sudo systemctl start mongod            # Linux

# Verify running
mongosh --eval "db.stats()"
```

---

### Issue: Authentication Failed

**Error:** `Authentication failed: 401 Unauthorized`

**Solution:**
1. Verify Azure AD credentials in `.env`
2. Check app permissions in Azure Portal
3. Regenerate client secret if expired

```bash
# Test authentication separately
curl -X POST https://login.microsoftonline.com/{TENANT_ID}/oauth2/v2.0/token \
  -d "client_id={CLIENT_ID}" \
  -d "client_secret={CLIENT_SECRET}" \
  -d "grant_type=client_credentials" \
  -d "scope=https://graph.microsoft.com/.default"
```

---

### Issue: Webhook Not Triggering

**Error:** No logs when replying to emails

**Solution:**

1. **Check Webhook Subscription:**
```bash
# List active subscriptions
curl -H "Authorization: Bearer {TOKEN}" \
  https://graph.microsoft.com/v1.0/subscriptions
```

2. **Create New Subscription:**
```bash
go run create-subscriptions.go https://your-ngrok-url.ngrok.io/webhooks/email
```

3. **Use ngrok for Local Testing:**
```bash
# Install ngrok
brew install ngrok

# Start tunnel
ngrok http 8080

# Copy HTTPS URL (e.g., https://abc123.ngrok.io)
# Update webhook subscription with this URL
```

---

### Issue: Emails Not Saving

**Error:** Email sent but not in database

**Check Logs:**
```bash
# Should see:
✅ Sent email saved to database: case_id=CASE2025-XXXX, message_id=OUT-...
```

**If Not:**
- Check MongoDB connection
- Check for errors in `database/email_service.go`
- Verify indices created

**Manual Save Test:**
```bash
mongosh ae_email_poc --eval '
db.sent_emails.insertOne({
  "case_id": "TEST-0001",
  "message_id": "TEST-MSG",
  "sender_email": "test@test.com",
  "receiver_emails": ["test@test.com"],
  "subject": {},
  "email_body": {},
  "timestamp": new Date()
})
'
```

---

### Issue: Thread Matching Not Working

**Symptoms:** Received emails have `case_id = null`

**Debug:**

1. **Check Subject Extraction:**
```bash
# Test utility function
go test ./utils/ -v -run TestExtractCaseIDFromSubject
```

2. **Check Server Logs:**
Look for:
```
🔍 Starting thread matching algorithm...
```

If missing, webhook not triggering.

3. **Manual Test:**
```bash
mongosh ae_email_poc --eval '
db.received_emails.find().sort({timestamp:-1}).limit(5).pretty()
'
```

Check if `headers` field is populated.

---

### Issue: Classification Wrong

**Symptoms:** Emails classified as "Unknown" when they should have category

**Debug:**

Check keywords in email:
```javascript
// In classification/classifier.go
// Mild: headache, tiredness, fatigue, drowsiness
// Moderate: nausea, vomiting, fever, rash, dizziness
// Severe: severe, serious, persistent, unbearable
// Critical: death, fatal, life-threatening, hospitalization
```

**Test Classification Directly:**
```bash
# Send with explicit keywords
curl -X POST http://localhost:8080/api/send-email \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "Test",
    "body": "Patient has severe persistent pain and is unable to function"
  }'
```

Reply → Should classify as "Severe" (has "severe" + "persistent")

---

## Complete Test Checklist

- [ ] **Prerequisites**
  - [ ] Go 1.19+ installed
  - [ ] MongoDB installed and running
  - [ ] .env file configured
  - [ ] Azure AD permissions set

- [ ] **Startup**
  - [ ] Application starts without errors
  - [ ] MongoDB connection successful
  - [ ] All indices created
  - [ ] Authentication successful
  - [ ] Test email received

- [ ] **Basic API Tests**
  - [ ] Health check returns 200
  - [ ] API documentation loads
  - [ ] Send simple email succeeds
  - [ ] Query sent emails works
  - [ ] Query received emails works
  - [ ] Query adverse events works
  - [ ] Query cases list works
  - [ ] Query case by ID works

- [ ] **Thread Matching**
  - [ ] Scenario A: Subject-based match works
  - [ ] Scenario B: Header-based match works
  - [ ] Scenario C: Fuzzy subject match works
  - [ ] Scenario D: Unmatched emails flagged

- [ ] **Classification**
  - [ ] Mild classification works
  - [ ] Moderate classification works
  - [ ] Severe classification works
  - [ ] Critical classification works

- [ ] **Advanced**
  - [ ] Multiple replies update same AE
  - [ ] MongoDB indices exist
  - [ ] Data persists after restart
  - [ ] Unit tests pass

---

## Summary

You now have a complete testing framework for the AE Email POC system. Follow the tests in order to verify all functionality works correctly.

For production deployment, also test:
- Load handling (multiple concurrent emails)
- Error recovery (MongoDB restart, network failures)
- Security (client state validation, input sanitization)
- Monitoring (logging, alerting, metrics)

**Next Steps:**
1. Run through all tests in this guide
2. Document any issues found
3. Test with real adverse event data
4. Set up production webhook with ngrok → public URL
5. Configure monitoring and alerting
