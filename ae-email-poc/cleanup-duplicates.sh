#!/bin/bash

# Script to clean up duplicate emails in the database

echo "================================================"
echo "🧹 Cleaning up duplicate emails"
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

echo "Finding duplicate received emails..."

# Find and display duplicates
$MONGO_CMD --eval '
var duplicates = db.received_emails.aggregate([
    { $group: {
        _id: "$message_id",
        count: { $sum: 1 },
        ids: { $push: "$_id" }
    }},
    { $match: { count: { $gt: 1 } }},
    { $sort: { count: -1 } }
]).toArray();

if (duplicates.length === 0) {
    print("✓ No duplicates found!");
} else {
    print("Found " + duplicates.length + " duplicate message_id(s):");
    duplicates.forEach(function(dup) {
        print("  message_id: " + dup._id + " appears " + dup.count + " times");
        // Keep the first document, remove the rest
        for (var i = 1; i < dup.ids.length; i++) {
            db.received_emails.deleteOne({ _id: dup.ids[i] });
            print("    Deleted duplicate document: " + dup.ids[i]);
        }
    });
    print("✅ Cleanup complete!");
}
'

echo ""
echo "================================================"
echo "Current counts:"
echo "================================================"

echo -n "sent_emails: "
$MONGO_CMD --eval "print(db.sent_emails.countDocuments())"

echo -n "received_emails: "
$MONGO_CMD --eval "print(db.received_emails.countDocuments())"

echo -n "adverse_events: "
$MONGO_CMD --eval "print(db.adverse_events.countDocuments())"

echo ""
echo "================================================"
