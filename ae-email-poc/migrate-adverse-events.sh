#!/bin/bash

# Script to migrate existing adverse events from old schema to new schema

echo "================================================"
echo "🔄 Migrating adverse events to new schema"
echo "================================================"
echo ""

# Check which mongo client is available
if command -v mongosh &> /dev/null; then
    MONGO_CMD="mongosh ae_email_poc --quiet"
elif command -v mongo &> /dev/null; then
    MONGO_CMD="mongo ae_email_poc --quiet"
else
    echo "❌ Neither mongosh nor mongo command found"
    exit 1
fi

echo "Step 1: Checking existing adverse events with old schema..."
echo ""

$MONGO_CMD --eval '
var oldEvents = db.adverse_events.find({source_message_ids: {$exists: true}}).toArray();
print("Found " + oldEvents.length + " adverse events with old schema (source_message_ids array)");
'

echo ""
echo "Step 2: Deleting old adverse events..."
echo ""

$MONGO_CMD --eval '
var result = db.adverse_events.deleteMany({});
print("Deleted " + result.deletedCount + " old adverse events");
'

echo ""
echo "Step 3: Creating new adverse events for each received email..."
echo ""

$MONGO_CMD --eval '
var receivedEmails = db.received_emails.find({case_id: {$ne: null}}).toArray();
print("Found " + receivedEmails.length + " received emails with case_id");
print("");

receivedEmails.forEach(function(email) {
    // Simple classification based on keywords
    var content = (email.subject_raw + " " + email.email_body_raw).toLowerCase();
    var category = "Unknown";

    if (content.indexOf("death") >= 0 || content.indexOf("fatal") >= 0 || content.indexOf("life-threatening") >= 0 || content.indexOf("hospitalization") >= 0) {
        category = "Critical";
    } else if (content.indexOf("severe") >= 0 || content.indexOf("serious") >= 0 || content.indexOf("persistent") >= 0 || content.indexOf("unbearable") >= 0) {
        category = "Severe";
    } else if (content.indexOf("moderate") >= 0 || content.indexOf("nausea") >= 0 || content.indexOf("vomiting") >= 0 || content.indexOf("dizziness") >= 0) {
        category = "Moderate";
    } else if (content.indexOf("mild") >= 0 || content.indexOf("headache") >= 0 || content.indexOf("fatigue") >= 0 || content.indexOf("tiredness") >= 0) {
        category = "Mild";
    }

    var description = email.email_body_raw;
    if (description.length > 200) {
        description = description.substring(0, 200) + "...";
    }

    var aeId = "AE-" + Date.now() + "-" + Math.floor(Math.random() * 1000);

    db.adverse_events.insertOne({
        case_id: email.case_id,
        adverse_event_id: aeId,
        source_message_id: email.message_id,
        description: description,
        adverse_event_category: category,
        parsed_fields: {
            sender_email: email.sender_email,
            subject: email.subject_raw
        },
        timestamp: email.timestamp || new Date()
    });

    print("  ✓ Created adverse event for message_id: " + email.message_id + " (case_id: " + email.case_id + ", category: " + category + ")");
});

print("");
print("✅ Created " + receivedEmails.length + " new adverse events");
'

echo ""
echo "Step 4: Verifying results..."
echo ""

$MONGO_CMD --eval '
print("Collection counts:");
print("  sent_emails: " + db.sent_emails.countDocuments());
print("  received_emails: " + db.received_emails.countDocuments());
print("  adverse_events: " + db.adverse_events.countDocuments());
print("");
print("Adverse events by case_id:");
var adverseEvents = db.adverse_events.find().sort({timestamp: -1}).toArray();
adverseEvents.forEach(function(ae) {
    print("  - " + ae.case_id + " | " + ae.adverse_event_category + " | message: " + ae.source_message_id);
});
'

echo ""
echo "================================================"
echo "✅ Migration complete!"
echo "================================================"
echo ""
