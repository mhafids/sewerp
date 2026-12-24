-- Remove dummy shipments created by the old courier shipment seeder.
-- Only rows with known seeded order numbers are removed; real shipments stay.
DELETE FROM fulfillment.courier_shipments
WHERE order_number IN (
    'ORDIDLMT32II', 'ORDIDLMS6635', 'ORDIDLN07V0F',
    'ORDIDLMRJDT4', 'ORDIDLUM3FJ', 'ORDIDLMVO1I5'
)
   OR order_number LIKE 'ORDSEED%';
