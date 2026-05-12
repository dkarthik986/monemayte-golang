import { NextResponse } from 'next/server';

export const config = {
  api: {
    bodyParser: false, // Disable bodyParser to handle file uploads
  },
};

export async function POST(req) {

  try {

    const formData = await req.formData();

    const file = formData.get("file");

    if (!file) {
      return NextResponse.json({ error: "No files received." }, { status: 400 });
    }

    const buffer = Buffer.from(await file.arrayBuffer());
    const filename = file.name.replaceAll(" ", "_");
    console.log(filename);

    const fileBlob = new Blob([buffer], { type: file.type });

    const newFormData = new FormData();

    // Append the Blob as a file to the FormData
    newFormData.append("file", fileBlob, filename);

    const targetEndUrl = process.env.CRM_IAM_SERVICE_ENDPOINT + '/general/s3/upload';

    const token = req.cookies.get('accessToken')?.value;

    if (!token) {
      return NextResponse.json({ error: 'Access token is missing or invalid' }, { status: 401 });
    }

    const response = await fetch(targetEndUrl, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token}`,
      },
      body: newFormData,
    });

    const data = await response.json();

    if (!response.ok) {
      return NextResponse.json({ error: data.message || 'Upload failed' }, { status: response.status });
    }

    return NextResponse.json(data, { status: response.status });

  }catch (error) {
    // Handle any errors that may occur during the file upload
    return NextResponse.json({ error: 'Error uploading file', details: error.message }, { status: 500 });
  }

}