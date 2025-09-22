// src/app/api/dashboard/route.ts
import { NextResponse } from 'next/server';

export async function GET() {
  try {
    const assetBase = process.env.NEXT_PUBLIC_ASSET_API_URL!;
    const formBase  = process.env.NEXT_PUBLIC_FORM_API_URL!;

    // Attempt asset fetch
    const assetUrl = `${assetBase}/assets`;
    console.log('Fetching assets from:', assetUrl);
    const assetsRes = await fetch(assetUrl, { credentials: 'include' });
    console.log('Asset response status:', assetsRes.status);
    if (!assetsRes.ok) throw new Error(`Asset service failed: ${assetsRes.status}`);

    // Attempt form fetch
    const formUrl = `${formBase}/submissions`;
    console.log('Fetching submissions from:', formUrl);
    const formsRes = await fetch(formUrl, { credentials: 'include' });
    console.log('Form response status:', formsRes.status);
    if (!formsRes.ok) throw new Error(`Form service failed: ${formsRes.status}`);

    const assetsData = await assetsRes.json();
    const formsData  = await formsRes.json();

    const assetCount = Array.isArray(assetsData) ? assetsData.length : assetsData.count ?? 0;
    const formCount  = Array.isArray(formsData)  ? formsData.length  : formsData.count  ?? 0;

    return NextResponse.json({ assetCount, formCount });
  } catch (err) {
    console.error('Dashboard aggregation error:', err);
    return NextResponse.json({ error: 'Failed to fetch dashboard counts' }, { status: 500 });
  }
}
