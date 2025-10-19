#!/bin/bash

# Script to drop old unique index on case_id in adverse_events collection

echo "================================================"
echo "🔧 Dropping old unique index on adverse_events"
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

echo "Checking existing indices on adverse_events collection..."
echo ""

$MONGO_CMD --eval '
db.adverse_events.getIndexes().forEach(function(idx) {
    print("Index: " + idx.name + " - Key: " + JSON.stringify(idx.key));
    if (idx.unique) {
        print("  ⚠️  UNIQUE index");
    }
});
'

echo ""
echo "Dropping old unique index idx_case_id if it exists..."
echo ""

$MONGO_CMD --eval '
var result = db.adverse_events.dropIndex("idx_case_id");
if (result.ok) {
    print("✅ Successfully dropped idx_case_id index");
} else {
    print("⚠️  Index may not exist or already dropped");
}
'

echo ""
echo "Creating new non-unique index on case_id..."
echo ""

$MONGO_CMD --eval '
db.adverse_events.createIndex(
    { "case_id": 1 },
    { name: "idx_case_id", background: true }
);
print("✅ Created new non-unique index on case_id");
'

echo ""
echo "Verifying new indices..."
echo ""

$MONGO_CMD --eval '
db.adverse_events.getIndexes().forEach(function(idx) {
    print("Index: " + idx.name + " - Key: " + JSON.stringify(idx.key));
    if (idx.unique) {
        print("  ⚠️  UNIQUE");
    } else {
        print("  ✓ Non-unique");
    }
});
'

echo ""
echo "================================================"
echo "✅ Index update complete!"
echo "================================================"
echo ""
echo "Now you can have multiple adverse events per case_id"
echo ""
